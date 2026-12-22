package contracts

import (
    "fmt"
    "time"
)

// SessionCheckpointMetadata is the cross-service checkpoint index record.
// The opaque LangGraph checkpoint payload is deliberately not represented here.
type SessionCheckpointMetadata struct {
    TenantID string `json:"tenant_id"`
    WorkspaceID string `json:"workspace_id"`
    ProjectID *string `json:"project_id"`
    AgentID string `json:"agent_id"`
    AgentAssignmentID string `json:"agent_assignment_id"`
    AgentDefinitionVersionID string `json:"agent_definition_version_id"`
    AgentSessionID string `json:"agent_session_id"`
    ThreadID string `json:"thread_id"`
    CheckpointNS string `json:"checkpoint_ns"`
    CheckpointID string `json:"checkpoint_id"`
    ParentCheckpointID *string `json:"parent_checkpoint_id"`
    SourceWorkflowRunID string `json:"source_workflow_run_id"`
    SourceWorkItemID string `json:"source_work_item_id"`
    SourceJobID string `json:"source_job_id"`
    ExecutionID string `json:"execution_id"`
    JobAttempt int64 `json:"job_attempt"`
    FencingToken int64 `json:"fencing_token"`
    SessionRevision int64 `json:"session_revision"`
    CreatedAt time.Time `json:"created_at"`
    RuntimeVersion string `json:"runtime_version"`
    GraphVersion string `json:"graph_version"`
    StateSchemaVersion int64 `json:"state_schema_version"`
}

// ValidateIdentity enforces the cross-field identity invariant not expressible
// in the portable JSON Schema.
func (m SessionCheckpointMetadata) ValidateIdentity() error {
    if m.AgentSessionID == "" || m.ThreadID != m.AgentSessionID {
        return fmt.Errorf("thread_id must equal agent_session_id")
    }
    return nil
}
