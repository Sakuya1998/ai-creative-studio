#!/usr/bin/env python3
"""Fail when event schema properties drift from Go/Python typed payload models."""
from __future__ import annotations

import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SCHEMA = ROOT / "packages/contracts/jsonschema/agent.execution.event.v1.schema.json"
GO_SOURCE = ROOT / "apps/control/internal/contracts/events.go"

sys.path.insert(0, str(ROOT / "apps/agent-engine" / "src"))
from agent_engine.contracts.events import (  # noqa: E402
    ArtifactProposedPayload, CancelledPayload, FailedPayload,
    InputRequiredPayload, ProgressedPayload, StartedPayload, SucceededPayload,
)

models = (
    StartedPayload, ProgressedPayload, InputRequiredPayload,
    ArtifactProposedPayload, SucceededPayload, FailedPayload, CancelledPayload,
)
schema_fields = set(json.loads(SCHEMA.read_text(encoding="utf-8"))["properties"]["payload"]["properties"])
python_fields = set().union(*(set(model.model_fields) for model in models))

go_text = GO_SOURCE.read_text(encoding="utf-8")
go_structs = ("EventBase", "StartedPayload", "ProgressedPayload", "InputRequiredPayload",
              "ArtifactProposedPayload", "SucceededPayload", "FailedPayload", "CancelledPayload")
go_fields: set[str] = set()
for struct_name in go_structs:
    match = re.search(rf"type\s+{struct_name}\s+struct\s*\{{([^}}]*)\}}", go_text, re.S)
    if not match:
        raise SystemExit(f"Go event model missing struct {struct_name}")
    go_fields.update(re.findall(r'json:"([a-z][a-z0-9_]*)', match.group(1)))

failures = []
for language, fields in (("Python", python_fields), ("Go", go_fields)):
    missing = sorted(schema_fields - fields)
    extra = sorted(fields - schema_fields)
    if missing or extra:
        failures.append(f"{language} event model drift: missing={missing}, extra={extra}")

if failures:
    print("\n".join(failures), file=sys.stderr)
    raise SystemExit(1)
print(f"Event model drift check passed: {len(schema_fields)} schema payload fields represented in Go and Python.")
