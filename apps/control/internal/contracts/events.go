package contracts

import (
    "encoding/json"
    "fmt"
    "time"
)

type EventBase struct {
    ExecutionID string `json:"execution_id"`
    JobID string `json:"job_id"`
    JobAttempt int64 `json:"job_attempt"`
    LeaseID string `json:"lease_id"`
    FencingToken int64 `json:"fencing_token"`
    AgentSessionID string `json:"agent_session_id"`
    SessionRevision int64 `json:"session_revision"`
    EventSequence int64 `json:"event_sequence"`
}
type EventContentRef struct {
    Kind string `json:"kind"`
    ID string `json:"id"`
}
type EventUsage struct {
    InputTokens int64 `json:"input_tokens,omitempty"`
    OutputTokens int64 `json:"output_tokens,omitempty"`
    TotalTokens int64 `json:"total_tokens,omitempty"`
    CostMicroUSD int64 `json:"cost_microusd,omitempty"`
}
type EventError struct {
    Code string `json:"code"`
    Category string `json:"category"`
    Message string `json:"message"`
    Retryable bool `json:"retryable"`
    DiagnosticID string `json:"diagnostic_id"`
    Details json.RawMessage `json:"details,omitempty"`
}
type StartedPayload struct {
    EventBase
    StartedAt time.Time `json:"started_at"`
    RuntimeInstanceID string `json:"runtime_instance_id"`
}
type ProgressedPayload struct {
    EventBase
    Stage string `json:"stage"`
    Message string `json:"message"`
    ProgressPercent *float64 `json:"progress_percent,omitempty"`
}
type InputRequiredPayload struct {
    EventBase
    InterruptID string `json:"interrupt_id"`
    ResumeRef string `json:"resume_ref"`
    ExpiresAt time.Time `json:"expires_at"`
    Question string `json:"question"`
    InputSchema json.RawMessage `json:"input_schema"`
}
type ArtifactProposedPayload struct {
    EventBase
    ProposalID string `json:"proposal_id"`
    ArtifactKind string `json:"artifact_kind"`
    ContentRef EventContentRef `json:"content_ref"`
    SHA256 string `json:"sha256"`
    SchemaVersion int64 `json:"schema_version"`
    Provenance json.RawMessage `json:"provenance"`
}
type SucceededPayload struct {
    EventBase
    ResultRef EventContentRef `json:"result_ref"`
    Usage EventUsage `json:"usage"`
    FinishedAt time.Time `json:"finished_at"`
}
type FailedPayload struct {
    EventBase
    Error EventError `json:"error"`
    FinishedAt time.Time `json:"finished_at"`
}
type CancelledPayload struct {
    EventBase
    Reason string `json:"reason"`
    FinishedAt time.Time `json:"finished_at"`
}

type ExecutionEvent struct {
    Envelope Envelope
    Payload any
}

func DecodeExecutionEvent(raw []byte) (ExecutionEvent, error) {
    var envelope Envelope
    if err := json.Unmarshal(raw, &envelope); err != nil {
        return ExecutionEvent{}, fmt.Errorf("decode event envelope: %w", err)
    }
    var payload any
    switch envelope.MessageType {
    case "agent.execution.started.v1": payload = &StartedPayload{}
    case "agent.execution.progressed.v1": payload = &ProgressedPayload{}
    case "agent.execution.input_required.v1": payload = &InputRequiredPayload{}
    case "agent.execution.artifact_proposed.v1": payload = &ArtifactProposedPayload{}
    case "agent.execution.succeeded.v1": payload = &SucceededPayload{}
    case "agent.execution.failed.v1": payload = &FailedPayload{}
    case "agent.execution.cancelled.v1": payload = &CancelledPayload{}
    default: return ExecutionEvent{}, fmt.Errorf("unsupported event message_type %q", envelope.MessageType)
    }
    if err := json.Unmarshal(envelope.Payload, payload); err != nil {
        return ExecutionEvent{}, fmt.Errorf("decode %s payload: %w", envelope.MessageType, err)
    }
    base := eventBase(payload)
    if base == nil || base.ExecutionID == "" || base.JobID == "" || base.JobAttempt < 1 ||
        base.LeaseID == "" || base.FencingToken < 1 || base.AgentSessionID == "" ||
        base.SessionRevision < 1 || base.EventSequence < 1 {
        return ExecutionEvent{}, fmt.Errorf("event payload missing required execution identity")
    }
    return ExecutionEvent{Envelope: envelope, Payload: payload}, nil
}

func eventBase(payload any) *EventBase {
    switch p := payload.(type) {
    case *StartedPayload: return &p.EventBase
    case *ProgressedPayload: return &p.EventBase
    case *InputRequiredPayload: return &p.EventBase
    case *ArtifactProposedPayload: return &p.EventBase
    case *SucceededPayload: return &p.EventBase
    case *FailedPayload: return &p.EventBase
    case *CancelledPayload: return &p.EventBase
    default: return nil
    }
}
