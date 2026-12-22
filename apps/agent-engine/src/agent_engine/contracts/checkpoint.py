"""Typed checkpoint metadata shared with the Go control plane."""
from __future__ import annotations

from datetime import datetime
from uuid import UUID

from pydantic import Field, model_validator

from .models import StrictModel


class SessionCheckpointMetadata(StrictModel):
    tenant_id: UUID
    workspace_id: UUID
    project_id: UUID | None
    agent_id: UUID
    agent_assignment_id: UUID
    agent_definition_version_id: UUID
    agent_session_id: UUID
    thread_id: UUID
    checkpoint_ns: str = Field(min_length=1, max_length=512)
    checkpoint_id: str = Field(min_length=1, max_length=512)
    parent_checkpoint_id: str | None = Field(default=None, min_length=1, max_length=512)
    source_workflow_run_id: UUID
    source_work_item_id: UUID
    source_job_id: UUID
    execution_id: UUID
    job_attempt: int = Field(ge=1)
    fencing_token: int = Field(ge=1)
    session_revision: int = Field(ge=1)
    created_at: datetime
    runtime_version: str = Field(min_length=1, max_length=128)
    graph_version: str = Field(min_length=1, max_length=128)
    state_schema_version: int = Field(ge=1)

    @model_validator(mode="after")
    def validate_thread_identity(self) -> "SessionCheckpointMetadata":
        if self.thread_id != self.agent_session_id:
            raise ValueError("thread_id must equal agent_session_id")
        return self
