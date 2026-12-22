from __future__ import annotations

import copy
import json
from pathlib import Path

import pytest
from pydantic import ValidationError

from agent_engine.contracts.events import AgentExecutionEvent
from agent_engine.contracts.models import AgentExecutionRequest, MessageEnvelope

ROOT = Path(__file__).resolve().parents[3]
FIXTURES = ROOT / "packages/contracts/fixtures"
SCENARIOS = json.loads((FIXTURES / "agent.execution.semantic.v1/scenarios.json").read_text(encoding="utf-8"))


def _event(step: dict) -> dict:
    message = json.loads((FIXTURES / step["fixture"]).read_text(encoding="utf-8"))
    payload = message["payload"]
    aggregate = message["aggregate"]
    for key, value in step.get("set", {}).items():
        if key == "message_id":
            message[key] = value
        elif key == "aggregate_version":
            aggregate["version"] = value
        else:
            payload[key] = value
    return message


def _apply(state: dict, message: dict) -> str:
    event = AgentExecutionEvent(
        envelope=MessageEnvelope.model_validate(message),
        payload=message["payload"],
    )
    payload = event.payload
    message_id = str(event.envelope.message_id)
    digest = json.dumps(message, sort_keys=True, separators=(",", ":"))
    inbox = state["inbox"]
    if message_id in inbox:
        old_hash, old_status = inbox[message_id]
        if old_hash != digest:
            inbox[message_id] = (old_hash, "quarantined")
            return "quarantined"
        if old_status == "applied":
            return "duplicate"
        if old_status == "quarantined":
            return "quarantined"
    else:
        inbox[message_id] = (digest, "pending")

    def quarantine() -> str:
        inbox[message_id] = (digest, "quarantined")
        return "quarantined"

    if (str(event.envelope.tenant_id) != state["tenant_id"]
        or str(payload.execution_id) != state["execution_id"]
        or str(payload.job_id) != state["job_id"]
        or str(event.envelope.aggregate.id) != state["job_id"]
        or payload.job_attempt != state["job_attempt"]
        or str(payload.agent_session_id) != state["agent_session_id"]
        or payload.session_revision != state["session_revision"]):
        return quarantine()
    if str(payload.lease_id) != state["active_lease_id"] or payload.fencing_token != state["active_fencing_token"]:
        return quarantine()
    if state["status"] in {"succeeded", "failed", "cancelled"}:
        inbox[message_id] = (digest, "applied")
        return "ignored_terminal"
    if payload.event_sequence <= state["last_event_sequence"]:
        return quarantine()
    if payload.event_sequence > state["last_event_sequence"] + 1:
        return "deferred"
    if event.envelope.aggregate.version != state["aggregate_version"] + 1:
        return "deferred"

    transitions = {
        "agent.execution.started.v1": ({"queued"}, "running"),
        "agent.execution.progressed.v1": ({"running"}, "running"),
        "agent.execution.artifact_proposed.v1": ({"running"}, "running"),
        "agent.execution.input_required.v1": ({"running"}, "waiting_input"),
        "agent.execution.succeeded.v1": ({"running", "waiting_input"}, "succeeded"),
        "agent.execution.failed.v1": ({"queued", "running", "waiting_input"}, "failed"),
        "agent.execution.cancelled.v1": ({"queued", "running", "waiting_input"}, "cancelled"),
    }
    allowed, next_status = transitions[event.envelope.message_type]
    if state["status"] not in allowed:
        return quarantine()
    state["status"] = next_status
    state["last_event_sequence"] = payload.event_sequence
    state["aggregate_version"] = event.envelope.aggregate.version
    inbox[message_id] = (digest, "applied")
    state["applied"].append(message_id)
    return "applied"


@pytest.mark.parametrize("scenario", SCENARIOS["scenarios"], ids=lambda item: item["name"])
def test_shared_semantic_scenarios_match_go_reducer(scenario: dict) -> None:
    state = copy.deepcopy(scenario["initial"])
    state["inbox"] = {}
    state["applied"] = []
    for step in scenario["steps"]:
        if "go_transition" in step:
            state["status"] = step["go_transition"]["status"]
            state["session_revision"] = step["go_transition"]["session_revision"]
            continue
        actual = _apply(state, _event(step))
        assert actual == step["expect"], (scenario["name"], step, actual)
    expected = scenario["expected"]
    assert state["status"] == expected["status"]
    assert state["session_revision"] == expected["session_revision"]
    assert state["last_event_sequence"] == expected["last_event_sequence"]
    assert state["aggregate_version"] == expected["aggregate_version"]
    assert sum(status == "applied" for _, status in state["inbox"].values()) == expected["applied_count"]
    assert sum(status == "quarantined" for _, status in state["inbox"].values()) == expected["quarantined_count"]


def test_shared_resume_command_is_valid_and_revision_bound() -> None:
    raw = (FIXTURES / SCENARIOS["resume_command_fixture"]).read_text(encoding="utf-8")
    message = json.loads(raw)
    request = AgentExecutionRequest.model_validate(message["payload"])
    assert request.execution_mode == "resume"
    assert request.resume is not None
    assert request.resume.expected_session_revision == request.session_revision


@pytest.mark.parametrize("mutation", ["new_with_resume", "revision_mismatch"])
def test_invalid_resume_pairings_are_rejected(mutation: str) -> None:
    message = json.loads((FIXTURES / SCENARIOS["resume_command_fixture"]).read_text(encoding="utf-8"))
    payload = copy.deepcopy(message["payload"])
    if mutation == "new_with_resume":
        payload["execution_mode"] = "new"
    else:
        payload["resume"]["expected_session_revision"] += 1
    with pytest.raises(ValidationError):
        AgentExecutionRequest.model_validate(payload)
