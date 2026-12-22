"""Typed Agent Execution v1 event payloads."""
from __future__ import annotations

from datetime import datetime
from typing import Any, Literal
from uuid import UUID

from pydantic import Field, model_validator

from .models import MessageEnvelope, StrictModel


class EventBase(StrictModel):
    execution_id: UUID
    job_id: UUID
    job_attempt: int = Field(ge=1)
    lease_id: UUID
    fencing_token: int = Field(ge=1)
    agent_session_id: UUID
    session_revision: int = Field(ge=1)
    event_sequence: int = Field(ge=1)


class StartedPayload(EventBase):
    started_at: datetime
    runtime_instance_id: str = Field(min_length=1)


class ProgressedPayload(EventBase):
    stage: str = Field(min_length=1)
    message: str = Field(max_length=2000)
    progress_percent: float | None = Field(default=None, ge=0, le=100)


class InputRequiredPayload(EventBase):
    interrupt_id: UUID
    resume_ref: str = Field(min_length=16)
    expires_at: datetime
    question: str = Field(min_length=1, max_length=10000)
    input_schema: dict[str, Any]


class ContentRef(StrictModel):
    kind: str
    id: UUID


class ArtifactProposedPayload(EventBase):
    proposal_id: UUID
    artifact_kind: str = Field(min_length=1)
    content_ref: ContentRef
    sha256: str = Field(pattern=r"^[a-f0-9]{64}$")
    schema_version: int = Field(ge=1)
    provenance: dict[str, Any]


class Usage(StrictModel):
    input_tokens: int = Field(default=0, ge=0)
    output_tokens: int = Field(default=0, ge=0)
    total_tokens: int = Field(default=0, ge=0)
    cost_microusd: int = Field(default=0, ge=0)


class SucceededPayload(EventBase):
    result_ref: ContentRef
    usage: Usage
    finished_at: datetime


class EventError(StrictModel):
    code: str = Field(pattern=r"^[A-Z][A-Z0-9_]{2,127}$")
    category: Literal[
        "validation", "permission", "budget", "deadline", "cancellation",
        "provider", "tool", "model", "checkpoint", "transient_infrastructure", "internal"
    ]
    message: str = Field(min_length=1, max_length=2000)
    retryable: bool
    diagnostic_id: UUID
    details: dict[str, Any] = Field(default_factory=dict)


class FailedPayload(EventBase):
    error: EventError
    finished_at: datetime


class CancelledPayload(EventBase):
    reason: str = Field(min_length=1, max_length=1000)
    finished_at: datetime


EventPayload = (
    StartedPayload | ProgressedPayload | InputRequiredPayload |
    ArtifactProposedPayload | SucceededPayload | FailedPayload | CancelledPayload
)

_EVENT_MODELS = {
    "agent.execution.started.v1": StartedPayload,
    "agent.execution.progressed.v1": ProgressedPayload,
    "agent.execution.input_required.v1": InputRequiredPayload,
    "agent.execution.artifact_proposed.v1": ArtifactProposedPayload,
    "agent.execution.succeeded.v1": SucceededPayload,
    "agent.execution.failed.v1": FailedPayload,
    "agent.execution.cancelled.v1": CancelledPayload,
}


class AgentExecutionEvent(StrictModel):
    envelope: MessageEnvelope
    payload: EventPayload

    @model_validator(mode="before")
    @classmethod
    def select_payload_model(cls, value: Any) -> Any:
        if isinstance(value, dict):
            envelope = value.get("envelope")
            if isinstance(envelope, MessageEnvelope):
                message_type = envelope.message_type
            elif isinstance(envelope, dict):
                message_type = envelope.get("message_type")
            else:
                message_type = None
            model = _EVENT_MODELS.get(message_type)
            if model is None:
                raise ValueError(f"unsupported event message_type: {message_type!r}")
            payload = value.get("payload")
            if isinstance(payload, dict):
                value = {**value, "payload": model.model_validate(payload)}
        return value

    @model_validator(mode="after")
    def validate_envelope_type(self) -> "AgentExecutionEvent":
        expected = _EVENT_MODELS.get(self.envelope.message_type)
        if expected is None or not isinstance(self.payload, expected):
            raise ValueError("event payload does not match envelope message_type")
        return self
