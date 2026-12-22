"""Canonical JSON Schema validation shared by Python command and event consumers."""
from __future__ import annotations

import json
from pathlib import Path
from typing import Any

from jsonschema import Draft202012Validator, FormatChecker
from referencing import Registry, Resource

CONTRACT_ROOT = Path(__file__).resolve().parents[5] / "packages" / "contracts" / "jsonschema"


def _validator(schema_name: str, schema_root: Path = CONTRACT_ROOT) -> Draft202012Validator:
    common_path = schema_root / "common-envelope.v1.schema.json"
    schema_path = schema_root / schema_name
    common = json.loads(common_path.read_text(encoding="utf-8"))
    schema = json.loads(schema_path.read_text(encoding="utf-8"))
    Draft202012Validator.check_schema(schema)
    registry = Registry().with_resource(common["$id"], Resource.from_contents(common))
    return Draft202012Validator(schema, registry=registry, format_checker=FormatChecker())


def validate_message(message: dict[str, Any], schema_name: str, schema_root: Path = CONTRACT_ROOT) -> None:
    """Raise jsonschema.ValidationError if a message violates the shared contract."""
    _validator(schema_name, schema_root).validate(message)
