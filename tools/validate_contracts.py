#!/usr/bin/env python3
"""Validate versioned JSON contract schemas and positive/negative fixtures."""
from __future__ import annotations

import json
import sys
from pathlib import Path

from jsonschema import Draft202012Validator, FormatChecker
from referencing import Registry, Resource

ROOT = Path(__file__).resolve().parents[1]
CONTRACTS = ROOT / "packages" / "contracts"
SCHEMAS = CONTRACTS / "jsonschema"
FIXTURES = CONTRACTS / "fixtures"


def load(path: Path):
    with path.open(encoding="utf-8") as stream:
        return json.load(stream)


def validator(schema_name: str) -> Draft202012Validator:
    schema = load(SCHEMAS / schema_name)
    common = load(SCHEMAS / "common-envelope.v1.schema.json")
    registry = Registry().with_resource(common["$id"], Resource.from_contents(common))
    Draft202012Validator.check_schema(schema)
    return Draft202012Validator(schema, registry=registry, format_checker=FormatChecker())


def main() -> int:
    checks = [
        ("agent.execution.requested.v1.schema.json", FIXTURES / "agent.execution.requested.v1"),
        ("agent.execution.event.v1.schema.json", FIXTURES / "agent.execution.event.v1"),
        ("agent.session.checkpoint.v1.schema.json", FIXTURES / "agent.session.checkpoint.v1"),
        ("internal-capability-request.v1.schema.json", FIXTURES / "internal-capability-request.v1"),
    ]
    count = 0
    failures: list[str] = []

    for schema_name, fixture_dir in checks:
        check = validator(schema_name)
        for path in sorted(fixture_dir.glob("valid-*.json")):
            errors = sorted(check.iter_errors(load(path)), key=lambda err: list(err.path))
            if errors:
                failures.extend(
                    f"{path.relative_to(ROOT)}: {' / '.join(map(str, err.path))}: {err.message}"
                    for err in errors
                )
            else:
                count += 1

        for path in sorted(fixture_dir.glob("invalid-*.json")):
            instance = load(path)
            errors = list(check.iter_errors(instance))
            if path.name == "invalid-thread-mismatch.json":
                # Cross-field thread/session identity is deliberately enforced by typed validators.
                if errors:
                    failures.append(f"{path.relative_to(ROOT)}: schema must leave cross-field identity to typed validation")
                else:
                    count += 1
                continue

            semantic_errors = []
            if schema_name == "internal-capability-request.v1.schema.json":
                context = instance.get("context", {})
                resource = instance.get("resource", {})
                if context.get("tenant_id") != resource.get("tenant_id"):
                    semantic_errors.append("context/resource tenant mismatch")
                if context.get("workspace_id") != resource.get("workspace_id"):
                    semantic_errors.append("context/resource workspace mismatch")
            if not errors and not semantic_errors:
                failures.append(f"{path.relative_to(ROOT)}: invalid fixture was unexpectedly accepted")
            else:
                count += 1

    event_check = validator("agent.execution.event.v1.schema.json")
    valid_event = load(FIXTURES / "agent.execution.event.v1" / "valid-progressed.json")
    for label, mutate in [
        ("missing event_sequence", lambda item: item["payload"].pop("event_sequence")),
        ("missing progress stage", lambda item: item["payload"].pop("stage")),
        ("invalid progress percent", lambda item: item["payload"].update(progress_percent=101)),
    ]:
        candidate = json.loads(json.dumps(valid_event))
        mutate(candidate)
        if not list(event_check.iter_errors(candidate)):
            failures.append(f"negative mutation unexpectedly accepted: {label}")
        else:
            count += 1

    if failures:
        print("\n".join(failures), file=sys.stderr)
        return 1
    print(f"Contract validation passed: {count} positive/negative checks.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
