from __future__ import annotations

import json
from pathlib import Path

import pytest
from pydantic import ValidationError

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
def test_valid_events_match_schema_and_envelope_model(path: Path) -> None:
    message = json.loads(path.read_text(encoding="utf-8"))
    validate_message(message, "agent.execution.event.v1.schema.json")
    MessageEnvelope.model_validate(message)
