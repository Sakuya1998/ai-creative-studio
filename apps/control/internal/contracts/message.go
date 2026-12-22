package contracts

import (
	"encoding/json"
	"fmt"
	"time"
)

type Aggregate struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Version int64  `json:"version"`
}

type Envelope struct {
	MessageID     string          `json:"message_id"`
	MessageType   string          `json:"message_type"`
	SchemaVersion int             `json:"schema_version"`
	OccurredAt    time.Time       `json:"occurred_at"`
	Producer      string          `json:"producer"`
	TenantID      string          `json:"tenant_id,omitempty"`
	WorkspaceID   string          `json:"workspace_id,omitempty"`
	CorrelationID string          `json:"correlation_id"`
	CausationID   string          `json:"causation_id,omitempty"`
	Aggregate     Aggregate       `json:"aggregate"`
	TraceContext  json.RawMessage `json:"trace_context,omitempty"`
	Payload       json.RawMessage `json:"payload"`
}

type ObjectRef struct {
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Version int64  `json:"version,omitempty"`
}

type ResumeRequest struct {
	ResumeRef               string `json:"resume_ref"`
	InputSubmissionID       string `json:"input_submission_id"`
	ExpectedSessionRevision int64  `json:"expected_session_revision"`
}

type SkillVersion struct {
	SkillID   string `json:"skill_id"`
	VersionID string `json:"version_id"`
}

type ToolGrant struct {
	ToolID     string   `json:"tool_id"`
	VersionID  string   `json:"version_id"`
	GrantID    string   `json:"grant_id"`
	Operations []string `json:"operations"`
}

type MemoryScope struct {
	WorkspaceID string  `json:"workspace_id"`
	ProjectID   *string `json:"project_id"`
}

type ResolvedManifest struct {
	RoleVersionID    string         `json:"role_version_id"`
	SkillVersions    []SkillVersion `json:"skill_versions"`
	ToolGrants       []ToolGrant    `json:"tool_grants"`
	PromptVersionID  string         `json:"prompt_version_id"`
	ModelPolicyID    string         `json:"model_policy_id"`
	MemoryScope      MemoryScope    `json:"memory_scope"`
	WorkspaceScopeID string         `json:"workspace_scope_id"`
}

type OutputContract struct {
	SchemaID      string `json:"schema_id"`
	SchemaVersion int64  `json:"schema_version"`
}

type ExecutionLimits struct {
	MaxSteps        int64 `json:"max_steps"`
	MaxToolCalls    int64 `json:"max_tool_calls"`
	MaxTokens       int64 `json:"max_tokens"`
	MaxCostMicroUSD int64 `json:"max_cost_microusd"`
	DeadlineSeconds int64 `json:"deadline_seconds"`
}

type ExecutionRequest struct {
	ExecutionID              string           `json:"execution_id"`
	WorkflowRunID            string           `json:"workflow_run_id"`
	WorkItemID               string           `json:"work_item_id"`
	JobID                    string           `json:"job_id"`
	JobAttempt               int64            `json:"job_attempt"`
	LeaseID                  string           `json:"lease_id"`
	FencingToken             int64            `json:"fencing_token"`
	LeaseExpiresAt           time.Time        `json:"lease_expires_at"`
	DeadlineAt               time.Time        `json:"deadline_at"`
	AgentAssignmentID        string           `json:"agent_assignment_id"`
	AgentID                  string           `json:"agent_id"`
	AgentDefinitionVersionID string           `json:"agent_definition_version_id"`
	AgentSessionID           string           `json:"agent_session_id"`
	SessionRevision          int64            `json:"session_revision"`
	GenerationAttemptID      string           `json:"generation_attempt_id"`
	ExecutionMode            string           `json:"execution_mode"`
	Resume                   *ResumeRequest   `json:"resume"`
	Objective                string           `json:"objective"`
	InputRefs                []ObjectRef      `json:"input_refs"`
	OutputContract           OutputContract   `json:"output_contract"`
	ResolvedManifest         ResolvedManifest `json:"resolved_manifest"`
	Limits                   ExecutionLimits  `json:"limits"`
	IdempotencyKey           string           `json:"idempotency_key"`
}

func ValidateExecutionRequestSemantics(request ExecutionRequest) error {
	switch request.ExecutionMode {
	case "new":
		if request.Resume != nil {
			return fmt.Errorf("new execution must not include resume details")
		}
	case "resume":
		if request.Resume == nil {
			return fmt.Errorf("resume execution requires resume details")
		}
		if request.Resume.ExpectedSessionRevision != request.SessionRevision {
			return fmt.Errorf("resume expected_session_revision must equal session_revision")
		}
	default:
		return fmt.Errorf("unsupported execution_mode %q", request.ExecutionMode)
	}
	return nil
}

func DecodeExecutionRequest(raw []byte) (Envelope, ExecutionRequest, error) {
	var envelope Envelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return envelope, ExecutionRequest{}, fmt.Errorf("decode envelope: %w", err)
	}
	if envelope.MessageType != "agent.execution.requested.v1" {
		return envelope, ExecutionRequest{}, fmt.Errorf("unexpected message_type %q", envelope.MessageType)
	}
	var payload ExecutionRequest
	if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
		return envelope, payload, fmt.Errorf("decode execution payload: %w", err)
	}
	if err := ValidateExecutionRequestSemantics(payload); err != nil {
		return envelope, payload, err
	}
	return envelope, payload, nil
}
