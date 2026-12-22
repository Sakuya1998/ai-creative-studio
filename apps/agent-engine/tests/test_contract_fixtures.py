from __future__ import annotations

import json
from pathlib import Path

import pytest
from pydantic import ValidationError

from agent_engine.contracts.checkpoint import SessionCheckpointMetadata
from agent_engine.contracts.events import AgentExecutionEvent
from agent_engine.contracts.models import AgentExecutionMessage, MessageEnvelope
from agent_engine.contracts.validation import validate_message

ROOT = Path(__file__).resolve().parents[3]
FIXTURES = ROOT / "packages" / "contracts" / "fixtures"


@pytest.mark.parametrize("path", sorted((FIXTURES / "agent.execution.requested.v1").glob("valid-*.json")))
def test_valid_commands_match_schema_and_typed_model(path: Path) -> None:
    message = json.loads(path.read_text(encoding="utf-8"))
    validate_message(message, "agent.execution.requested.v1.schema.json")
    envelope = MessageEnvelope.model_validate(message)
    AgentExecutionMessage(envelope=envelope, payload=message["payload"])


@pytest.mark.parametrize("path", sorted((FIXTURES / "agent.execution.requested.v1").glob("invalid-*.json")))
def test_invalid_commands_are_rejected(path: Path) -> None:
    message = json.loads(path.read_text(encoding="utf-8"))
    with pytest.raises(Exception):
        validate_message(message, "agent.execution.requested.v1.schema.json")
    with pytest.raises((ValidationError, ValueError)):
        AgentExecutionMessage(
            envelope=MessageEnvelope.model_validate(message),
            payload=message["payload"],
        )


@pytest.mark.parametrize("path", sorted((FIXTURES / "agent.execution.event.v1").glob("valid-*.json")))
def test_valid_events_match_schema_and_typed_payload(path: Path) -> None:
    message = json.loads(path.read_text(encoding="utf-8"))
    validate_message(message, "agent.execution.event.v1.schema.json")
    event = AgentExecutionEvent(
        envelope=MessageEnvelope.model_validate(message),
        payload=message["payload"],
    )
    assert event.payload.execution_id
    assert event.payload.event_sequence >= 1


def test_event_rejects_payload_variant_mismatch() -> None:
    started = json.loads((FIXTURES / "agent.execution.event.v1" / "valid-started.json").read_text(encoding="utf-8"))
    progressed = json.loads((FIXTURES / "agent.execution.event.v1" / "valid-progressed.json").read_text(encoding="utf-8"))
    with pytest.raises(ValidationError):
        AgentExecutionEvent(
            envelope=MessageEnvelope.model_validate(started),
            payload=progressed["payload"],
        )


def test_event_rejects_unknown_message_type() -> None:
    started = json.loads((FIXTURES / "agent.execution.event.v1" / "valid-started.json").read_text(encoding="utf-8"))
    started["message_type"] = "agent.execution.unknown.v1"
    with pytest.raises(ValidationError):
        AgentExecutionEvent(
            envelope=MessageEnvelope.model_validate(started),
            payload=started["payload"],
        )


@pytest.mark.parametrize("path", sorted((FIXTURES / "agent.session.checkpoint.v1").glob("valid-*.json")))
def test_valid_checkpoint_metadata_matches_schema_and_model(path: Path) -> None:
    metadata = json.loads(path.read_text(encoding="utf-8"))
    validate_message(metadata, "agent.session.checkpoint.v1.schema.json")
    SessionCheckpointMetadata.model_validate(metadata)


@pytest.mark.parametrize("path", sorted((FIXTURES / "agent.session.checkpoint.v1").glob("invalid-*.json")))
def test_invalid_checkpoint_metadata_is_rejected(path: Path) -> None:
    metadata = json.loads(path.read_text(encoding="utf-8"))
    if path.name == "invalid-thread-mismatch.json":
        validate_message(metadata, "agent.session.checkpoint.v1.schema.json")
        with pytest.raises(ValidationError):
            SessionCheckpointMetadata.model_validate(metadata)
    else:
        with pytest.raises(Exception):
            validate_message(metadata, "agent.session.checkpoint.v1.schema.json")
        with pytest.raises(ValidationError):
            SessionCheckpointMetadata.model_validate(metadata)
