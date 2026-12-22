package contracts

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type semanticScenarioFile struct {
	Version int `json:"version"`
	ResumeCommandFixture string `json:"resume_command_fixture"`
	Scenarios []semanticScenario `json:"scenarios"`
}
type semanticScenario struct {
	Name string `json:"name"`
	Initial semanticInitial `json:"initial"`
	Steps []semanticStep `json:"steps"`
	Expected semanticExpected `json:"expected"`
}
type semanticInitial struct {
	TenantID string `json:"tenant_id"`
	ExecutionID string `json:"execution_id"`
	JobID string `json:"job_id"`
	JobAttempt int64 `json:"job_attempt"`
	AgentSessionID string `json:"agent_session_id"`
	SessionRevision int64 `json:"session_revision"`
	ActiveLeaseID string `json:"active_lease_id"`
	ActiveFencingToken int64 `json:"active_fencing_token"`
	LastEventSequence int64 `json:"last_event_sequence"`
	AggregateVersion int64 `json:"aggregate_version"`
	Status ExecutionStatus `json:"status"`
}
type semanticStep struct {
	Fixture string `json:"fixture"`
	Set map[string]any `json:"set"`
	Expect string `json:"expect"`
	GoTransition *struct {
		Status ExecutionStatus `json:"status"`
		SessionRevision int64 `json:"session_revision"`
	} `json:"go_transition"`
}
type semanticExpected struct {
	Status ExecutionStatus `json:"status"`
	SessionRevision int64 `json:"session_revision"`
	LastEventSequence int64 `json:"last_event_sequence"`
	AggregateVersion int64 `json:"aggregate_version"`
	AppliedCount int `json:"applied_count"`
	QuarantinedCount int `json:"quarantined_count"`
}

func loadSemanticScenarios(t *testing.T) semanticScenarioFile {
	t.Helper()
	root := repoRoot(t)
	path := filepath.Join(root, "packages/contracts/fixtures/agent.execution.semantic.v1/scenarios.json")
	raw, err := os.ReadFile(path)
	if err != nil { t.Fatal(err) }
	var file semanticScenarioFile
	if err := json.Unmarshal(raw, &file); err != nil { t.Fatal(err) }
	return file
}

func TestSharedSemanticScenarios(t *testing.T) {
	root := repoRoot(t)
	file := loadSemanticScenarios(t)
	for _, scenario := range file.Scenarios {
		t.Run(scenario.Name, func(t *testing.T) {
			p := ExecutionProjection{
				TenantID: scenario.Initial.TenantID, ExecutionID: scenario.Initial.ExecutionID,
				JobID: scenario.Initial.JobID, JobAttempt: scenario.Initial.JobAttempt,
				AgentSessionID: scenario.Initial.AgentSessionID, SessionRevision: scenario.Initial.SessionRevision,
				ActiveLeaseID: scenario.Initial.ActiveLeaseID, ActiveFencingToken: scenario.Initial.ActiveFencingToken,
				LastEventSequence: scenario.Initial.LastEventSequence, AggregateVersion: scenario.Initial.AggregateVersion,
				Status: scenario.Initial.Status, Inbox: map[string]InboxEntry{},
			}
			for index, step := range scenario.Steps {
				if step.GoTransition != nil {
					p.Status = step.GoTransition.Status
					p.SessionRevision = step.GoTransition.SessionRevision
					continue
				}
				raw, err := os.ReadFile(filepath.Join(root, "packages/contracts/fixtures", step.Fixture))
				if err != nil { t.Fatal(err) }
				var message map[string]any
				if err := json.Unmarshal(raw, &message); err != nil { t.Fatal(err) }
				payload := message["payload"].(map[string]any)
				aggregate := message["aggregate"].(map[string]any)
				for key, value := range step.Set {
					switch key {
					case "message_id": message[key] = value
					case "event_sequence", "fencing_token", "session_revision": payload[key] = value
					case "aggregate_version": aggregate["version"] = value
					}
				}
				raw, err = json.Marshal(message)
				if err != nil { t.Fatal(err) }
				event, err := DecodeExecutionEvent(raw)
				if err != nil { t.Fatalf("step %d decode: %v", index, err) }
				sum := sha256.Sum256(raw)
				result := ApplyExecutionEvent(&p, event, hex.EncodeToString(sum[:]))
				if string(result.Disposition) != step.Expect {
					t.Fatalf("step %d expected %s, got %+v", index, step.Expect, result)
				}
			}
			if p.Status != scenario.Expected.Status ||
				p.SessionRevision != scenario.Expected.SessionRevision ||
				p.LastEventSequence != scenario.Expected.LastEventSequence ||
				p.AggregateVersion != scenario.Expected.AggregateVersion {
				t.Fatalf("projection mismatch: %+v expected %+v", p, scenario.Expected)
			}
			applied, quarantined := 0, 0
			for _, entry := range p.Inbox {
				if entry.Status == InboxApplied { applied++ }
				if entry.Status == InboxQuarantined { quarantined++ }
			}
			if applied != scenario.Expected.AppliedCount || quarantined != scenario.Expected.QuarantinedCount {
				t.Fatalf("inbox counts applied=%d quarantined=%d expected=%+v", applied, quarantined, scenario.Expected)
			}
		})
	}
}

func TestGoResumeCommandSemanticsMatchSharedFixture(t *testing.T) {
	root := repoRoot(t)
	file := loadSemanticScenarios(t)
	raw, err := os.ReadFile(filepath.Join(root, "packages/contracts/fixtures", file.ResumeCommandFixture))
	if err != nil { t.Fatal(err) }
	_, request, err := DecodeExecutionRequest(raw)
	if err != nil { t.Fatal(err) }
	if request.ExecutionMode != "resume" || request.Resume == nil {
		t.Fatalf("resume command lost its resume pairing: %+v", request)
	}
	if request.Resume.ExpectedSessionRevision != request.SessionRevision {
		t.Fatalf("resume revision mismatch: request=%d resume=%d", request.SessionRevision, request.Resume.ExpectedSessionRevision)
	}
}

func TestGoRejectsInvalidResumePairings(t *testing.T) {
	root := repoRoot(t)
	file := loadSemanticScenarios(t)
	raw, err := os.ReadFile(filepath.Join(root, "packages/contracts/fixtures", file.ResumeCommandFixture))
	if err != nil { t.Fatal(err) }
	for _, mutation := range []string{"new_with_resume", "revision_mismatch"} {
		t.Run(mutation, func(t *testing.T) {
			var message map[string]any
			if err := json.Unmarshal(raw, &message); err != nil { t.Fatal(err) }
			payload := message["payload"].(map[string]any)
			resume := payload["resume"].(map[string]any)
			if mutation == "new_with_resume" {
				payload["execution_mode"] = "new"
			} else {
				resume["expected_session_revision"] = resume["expected_session_revision"].(float64) + 1
			}
			changed, err := json.Marshal(message)
			if err != nil { t.Fatal(err) }
			if _, _, err := DecodeExecutionRequest(changed); err == nil {
				t.Fatalf("%s unexpectedly accepted", mutation)
			}
		})
	}
}
