"""Typed Python views over the shared Agent Execution v1 JSON contracts."""
from __future__ import annotations

from datetime import datetime
from typing import Any, Literal
from uuid import UUID

from pydantic import BaseModel, ConfigDict, Field, model_validator


class StrictModel(BaseModel):
    model_config = ConfigDict(extra="forbid", frozen=True)


class Aggregate(StrictModel):
    type: str = Field(min_length=1)
    id: UUID
    version: int = Field(ge=1)


class MessageEnvelope(StrictModel):
    message_id: UUID
    message_type: str = Field(min_length=3)
    schema_version: Literal[1]
    occurred_at: datetime
    producer: str = Field(min_length=1)
    tenant_id: UUID | None = None
    workspace_id: UUID | None = None
    correlation_id: UUID
    causation_id: UUID | None = None
    aggregate: Aggregate
    trace_context: dict[str, Any] | None = None
    payload: dict[str, Any]


class ObjectRef(StrictModel):
    kind: Literal["artifact", "artifact_version", "asset", "source_segment", "story_element", "workspace_object", "memory_record"]
    id: UUID
    version: int | None = Field(default=None, ge=1)


class ResumeRequest(StrictModel):
    resume_ref: str = Field(min_length=16, max_length=2048)
    input_submission_id: UUID
    expected_session_revision: int = Field(ge=1)


class SkillVersion(StrictModel):
    skill_id: UUID
    version_id: UUID


class ToolGrant(StrictModel):
    tool_id: UUID
    version_id: UUID
    grant_id: UUID
    operations: list[str] = Field(min_length=1)


class MemoryScope(StrictModel):
    workspace_id: UUID
    project_id: UUID | None


class ResolvedManifest(StrictModel):
    role_version_id: UUID
    skill_versions: list[SkillVersion] = Field(max_length=100)
    tool_grants: list[ToolGrant] = Field(max_length=100)
    prompt_version_id: UUID
    model_policy_id: UUID
    memory_scope: MemoryScope
    workspace_scope_id: UUID


class OutputContract(StrictModel):
    schema_id: str = Field(pattern=r"^[a-z][a-z0-9_.-]{1,127}$")
    schema_version: int = Field(ge=1)


class ExecutionLimits(StrictModel):
    max_steps: int = Field(ge=1, le=10000)
    max_tool_calls: int = Field(ge=0, le=10000)
    max_tokens: int = Field(ge=1, le=10000000)
    max_cost_microusd: int = Field(ge=0)
    deadline_seconds: int = Field(ge=1, le=604800)


class AgentExecutionRequest(StrictModel):
    execution_id: UUID
    workflow_run_id: UUID
    work_item_id: UUID
    job_id: UUID
    job_attempt: int = Field(ge=1)
    lease_id: UUID
    fencing_token: int = Field(ge=1)
    lease_expires_at: datetime
    deadline_at: datetime
    agent_assignment_id: UUID
    agent_id: UUID
    agent_definition_version_id: UUID
    agent_session_id: UUID
    session_revision: int = Field(ge=1)
    generation_attempt_id: UUID
    execution_mode: Literal["new", "resume"]
    resume: ResumeRequest | None
    objective: str = Field(min_length=1, max_length=20000)
    input_refs: list[ObjectRef] = Field(max_length=1000)
    output_contract: OutputContract
    resolved_manifest: ResolvedManifest
    limits: ExecutionLimits
    idempotency_key: str = Field(min_length=1, max_length=255)

    @model_validator(mode="after")
    def validate_resume_pairing(self) -> "AgentExecutionRequest":
        if self.execution_mode == "new" and self.resume is not None:
            raise ValueError("new execution must have resume=null")
        if self.execution_mode == "resume" and self.resume is None:
            raise ValueError("resume execution requires resume details")
        if self.resume is not None and self.resume.expected_session_revision != self.session_revision:
            raise ValueError("resume expected_session_revision must equal session_revision")
        return self


class AgentExecutionMessage(StrictModel):
    envelope: MessageEnvelope
    payload: AgentExecutionRequest

    @model_validator(mode="after")
    def validate_type(self) -> "AgentExecutionMessage":
        if self.envelope.message_type != "agent.execution.requested.v1":
            raise ValueError("unexpected message_type")
        return self
