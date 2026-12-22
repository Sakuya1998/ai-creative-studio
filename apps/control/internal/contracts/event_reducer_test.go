package contracts

import (
	"encoding/json"
	"testing"
	"time"
)

func reducerFixture(messageID, messageType string, sequence, aggregateVersion, fencing int64) ExecutionEvent {
	payload := ProgressedPayload{EventBase: EventBase{
		ExecutionID: "exec-1", JobID: "job-1", JobAttempt: 1, LeaseID: "lease-1",
		FencingToken: fencing, AgentSessionID: "session-1", SessionRevision: 1,
		EventSequence: sequence,
	}, Stage: "writing", Message: "progress"}
	if messageType == "agent.execution.started.v1" {
		payload = ProgressedPayload{EventBase: payload.EventBase, Stage: "start", Message: "started"}
	}
	return ExecutionEvent{Envelope: Envelope{
		MessageID: messageID, MessageType: messageType, TenantID: "tenant-1",
		Aggregate: Aggregate{Type: "job", ID: "job-1", Version: aggregateVersion},
		OccurredAt: time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC),
	}, Payload: &payload}
}

func reducerProjection() ExecutionProjection {
	return ExecutionProjection{
		TenantID: "tenant-1", ExecutionID: "exec-1", JobID: "job-1", JobAttempt: 1,
		AgentSessionID: "session-1", SessionRevision: 1, ActiveLeaseID: "lease-1",
		ActiveFencingToken: 7, Status: ExecutionQueued, Inbox: map[string]InboxEntry{},
	}
}

func TestApplyExecutionEventIdempotencyAndPayloadConflict(t *testing.T) {
	p := reducerProjection()
	event := reducerFixture("message-1", "agent.execution.started.v1", 1, 1, 7)
	if got := ApplyExecutionEvent(&p, event, "hash-a"); got.Disposition != EventApplied {
		t.Fatalf("first delivery: %+v", got)
	}
	if got := ApplyExecutionEvent(&p, event, "hash-a"); got.Disposition != EventDuplicate {
		t.Fatalf("redelivery: %+v", got)
	}
	if got := ApplyExecutionEvent(&p, event, "hash-b"); got.Disposition != EventQuarantined || got.Reason != "message_id_payload_hash_conflict" {
		t.Fatalf("conflicting message id: %+v", got)
	}
	if p.LastEventSequence != 1 || p.AggregateVersion != 1 || len(p.Applied) != 1 {
		t.Fatalf("duplicate changed projection: %+v", p)
	}
}

func TestApplyExecutionEventDefersGapAndAllowsRetry(t *testing.T) {
	p := reducerProjection()
	gap := reducerFixture("message-2", "agent.execution.progressed.v1", 2, 2, 7)
	if got := ApplyExecutionEvent(&p, gap, "hash-2"); got.Disposition != EventDeferred || got.Reason != "sequence_gap" {
		t.Fatalf("gap: %+v", got)
	}
	start := reducerFixture("message-1", "agent.execution.started.v1", 1, 1, 7)
	if got := ApplyExecutionEvent(&p, start, "hash-1"); got.Disposition != EventApplied {
		t.Fatalf("predecessor: %+v", got)
	}
	if got := ApplyExecutionEvent(&p, gap, "hash-2"); got.Disposition != EventApplied {
		t.Fatalf("gap retry: %+v", got)
	}
}

func TestApplyExecutionEventRejectsStaleFencingAndReplay(t *testing.T) {
	t.Run("stale fencing", func(t *testing.T) {
		p := reducerProjection()
		event := reducerFixture("message-1", "agent.execution.started.v1", 1, 1, 6)
		if got := ApplyExecutionEvent(&p, event, "hash"); got.Disposition != EventQuarantined || got.Reason != "stale_fencing" {
			t.Fatalf("stale fence: %+v", got)
		}
	})
	t.Run("different message replay", func(t *testing.T) {
		p := reducerProjection()
		first := reducerFixture("message-1", "agent.execution.started.v1", 1, 1, 7)
		second := reducerFixture("message-2", "agent.execution.progressed.v1", 1, 2, 7)
		if got := ApplyExecutionEvent(&p, first, "hash-1"); got.Disposition != EventApplied {
			t.Fatal(got)
		}
		if got := ApplyExecutionEvent(&p, second, "hash-2"); got.Disposition != EventQuarantined || got.Reason != "sequence_replay_anomaly" {
			t.Fatalf("replay: %+v", got)
		}
	})
}

func TestApplyExecutionEventTerminalStateIsImmutable(t *testing.T) {
	p := reducerProjection()
	start := reducerFixture("message-1", "agent.execution.started.v1", 1, 1, 7)
	if got := ApplyExecutionEvent(&p, start, "hash-1"); got.Disposition != EventApplied {
		t.Fatal(got)
	}
	done := reducerFixture("message-2", "agent.execution.succeeded.v1", 2, 2, 7)
	if got := ApplyExecutionEvent(&p, done, "hash-2"); got.Disposition != EventApplied {
		t.Fatal(got)
	}
	late := reducerFixture("message-3", "agent.execution.progressed.v1", 3, 3, 7)
	if got := ApplyExecutionEvent(&p, late, "hash-3"); got.Disposition != EventIgnoredFinal {
		t.Fatalf("late event: %+v", got)
	}
	if p.Status != ExecutionSucceeded || p.LastEventSequence != 2 || p.AggregateVersion != 2 {
		t.Fatalf("terminal projection mutated: %+v", p)
	}
}

func TestApplyExecutionEventDefersAggregateVersionConflict(t *testing.T) {
	p := reducerProjection()
	event := reducerFixture("message-1", "agent.execution.started.v1", 1, 2, 7)
	if got := ApplyExecutionEvent(&p, event, "hash"); got.Disposition != EventDeferred || got.Reason != "aggregate_version_conflict" {
		t.Fatalf("version conflict: %+v", got)
	}
	if p.LastEventSequence != 0 || p.Status != ExecutionQueued {
		t.Fatalf("conflict mutated projection: %+v", p)
	}
}

func TestValidateProjectionIdentity(t *testing.T) {
	p := reducerProjection()
	if err := ValidateProjectionIdentity(p); err != nil {
		t.Fatal(err)
	}
	p.ActiveFencingToken = 0
	if err := ValidateProjectionIdentity(p); err == nil {
		t.Fatal("incomplete projection unexpectedly accepted")
	}
}

func TestReducerFixturesRemainJSONSerializable(t *testing.T) {
	event := reducerFixture("message-1", "agent.execution.started.v1", 1, 1, 7)
	if _, err := json.Marshal(event.Envelope); err != nil {
		t.Fatal(err)
	}
}
