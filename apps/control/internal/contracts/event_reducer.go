package contracts

import "fmt"

// ExecutionStatus is the Go control-plane projection, not the Agent Engine graph state.
type ExecutionStatus string

const (
	ExecutionQueued ExecutionStatus = "queued"
	ExecutionRunning ExecutionStatus = "running"
	ExecutionWaitingInput ExecutionStatus = "waiting_input"
	ExecutionSucceeded ExecutionStatus = "succeeded"
	ExecutionFailed ExecutionStatus = "failed"
	ExecutionCancelled ExecutionStatus = "cancelled"
)

type InboxStatus string
const (
	InboxPending InboxStatus = "pending"
	InboxApplied InboxStatus = "applied"
	InboxQuarantined InboxStatus = "quarantined"
)

type InboxEntry struct { PayloadHash string; Status InboxStatus; FailureCode string }
type AppliedEvent struct { PayloadHash string; Sequence int64; MessageType string }

type ExecutionProjection struct {
	TenantID string
	ExecutionID string
	JobID string
	JobAttempt int64
	AgentSessionID string
	SessionRevision int64
	ActiveLeaseID string
	ActiveFencingToken int64
	LastEventSequence int64
	AggregateVersion int64
	Status ExecutionStatus
	Inbox map[string]InboxEntry
	Applied []AppliedEvent
}

type EventDisposition string
const (
	EventApplied EventDisposition = "applied"
	EventDuplicate EventDisposition = "duplicate"
	EventDeferred EventDisposition = "deferred"
	EventQuarantined EventDisposition = "quarantined"
	EventIgnoredFinal EventDisposition = "ignored_terminal"
)
type EventApplyResult struct { Disposition EventDisposition; Reason string }

func (p *ExecutionProjection) ensureMaps() {
	if p.Inbox == nil { p.Inbox = make(map[string]InboxEntry) }
}

// ApplyExecutionEvent is a deterministic reducer. The caller must execute it
// under the aggregate's database lock and persist inbox, projection and outbox
// changes in one transaction. payloadHash is the SHA-256 of canonical message bytes.
func ApplyExecutionEvent(p *ExecutionProjection, event ExecutionEvent, payloadHash string) EventApplyResult {
	if p == nil { return EventApplyResult{Disposition: EventQuarantined, Reason: "missing_projection"} }
	p.ensureMaps()
	e := event.Envelope
	base := eventBase(event.Payload)
	if e.MessageID == "" || e.TenantID == "" || e.Aggregate.Type != "job" ||
		e.Aggregate.ID == "" || e.Aggregate.Version < 1 || payloadHash == "" || base == nil {
		return EventApplyResult{Disposition: EventQuarantined, Reason: "invalid_envelope_identity"}
	}
	if existing, ok := p.Inbox[e.MessageID]; ok {
		if existing.PayloadHash != payloadHash {
			return EventApplyResult{Disposition: EventQuarantined, Reason: "message_id_payload_hash_conflict"}
		}
		switch existing.Status {
		case InboxApplied:
			return EventApplyResult{Disposition: EventDuplicate, Reason: "already_applied"}
		case InboxQuarantined:
			return EventApplyResult{Disposition: EventQuarantined, Reason: existing.FailureCode}
		}
	} else {
		p.Inbox[e.MessageID] = InboxEntry{PayloadHash: payloadHash, Status: InboxPending}
	}
	quarantine := func(reason string) EventApplyResult {
		p.Inbox[e.MessageID] = InboxEntry{PayloadHash: payloadHash, Status: InboxQuarantined, FailureCode: reason}
		return EventApplyResult{Disposition: EventQuarantined, Reason: reason}
	}
	if p.TenantID != e.TenantID || p.ExecutionID != base.ExecutionID ||
		p.JobID != base.JobID || e.Aggregate.ID != base.JobID ||
		p.JobAttempt != base.JobAttempt || p.AgentSessionID != base.AgentSessionID ||
		p.SessionRevision != base.SessionRevision {
		return quarantine("execution_identity_mismatch")
	}
	if p.ActiveLeaseID != base.LeaseID || p.ActiveFencingToken != base.FencingToken {
		return quarantine("stale_fencing")
	}
	if isTerminalExecutionStatus(p.Status) {
		// Acknowledge late runtime events without mutating the terminal projection.
		p.Inbox[e.MessageID] = InboxEntry{PayloadHash: payloadHash, Status: InboxApplied}
		return EventApplyResult{Disposition: EventIgnoredFinal, Reason: "terminal_state_immutable"}
	}
	if base.EventSequence <= p.LastEventSequence {
		return quarantine("sequence_replay_anomaly")
	}
	if base.EventSequence > p.LastEventSequence+1 {
		return EventApplyResult{Disposition: EventDeferred, Reason: "sequence_gap"}
	}
	if e.Aggregate.Version != p.AggregateVersion+1 {
		return EventApplyResult{Disposition: EventDeferred, Reason: "aggregate_version_conflict"}
	}
	next, ok := nextExecutionStatus(p.Status, e.MessageType)
	if !ok { return quarantine("invalid_status_transition") }
	p.Status = next
	p.LastEventSequence = base.EventSequence
	p.AggregateVersion = e.Aggregate.Version
	p.Inbox[e.MessageID] = InboxEntry{PayloadHash: payloadHash, Status: InboxApplied}
	p.Applied = append(p.Applied, AppliedEvent{PayloadHash: payloadHash, Sequence: base.EventSequence, MessageType: e.MessageType})
	return EventApplyResult{Disposition: EventApplied}
}

func isTerminalExecutionStatus(status ExecutionStatus) bool {
	return status == ExecutionSucceeded || status == ExecutionFailed || status == ExecutionCancelled
}
func nextExecutionStatus(current ExecutionStatus, messageType string) (ExecutionStatus, bool) {
	switch messageType {
	case "agent.execution.started.v1":
		return ExecutionRunning, current == ExecutionQueued
	case "agent.execution.progressed.v1", "agent.execution.artifact_proposed.v1":
		return ExecutionRunning, current == ExecutionRunning
	case "agent.execution.input_required.v1":
		return ExecutionWaitingInput, current == ExecutionRunning
	case "agent.execution.succeeded.v1":
		return ExecutionSucceeded, current == ExecutionRunning || current == ExecutionWaitingInput
	case "agent.execution.failed.v1":
		return ExecutionFailed, current == ExecutionQueued || current == ExecutionRunning || current == ExecutionWaitingInput
	case "agent.execution.cancelled.v1":
		return ExecutionCancelled, current == ExecutionQueued || current == ExecutionRunning || current == ExecutionWaitingInput
	default:
		return current, false
	}
}
func ValidateProjectionIdentity(p ExecutionProjection) error {
	if p.TenantID == "" || p.ExecutionID == "" || p.JobID == "" || p.JobAttempt < 1 ||
		p.AgentSessionID == "" || p.SessionRevision < 1 || p.ActiveLeaseID == "" ||
		p.ActiveFencingToken < 1 || p.AggregateVersion < 0 || p.LastEventSequence < 0 {
		return fmt.Errorf("execution projection has incomplete identity or version state")
	}
	return nil
}
