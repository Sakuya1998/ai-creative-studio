#!/usr/bin/env python3
"""Parse the internal OpenAPI document and validate local component references."""
from __future__ import annotations

import sys
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[1]
SPEC = ROOT / "packages/contracts/openapi/control-plane-internal-v1.yaml"


def resolve(document: dict, ref: str):
    if not ref.startswith("#/"):
        raise ValueError(f"external reference is forbidden in internal contract: {ref}")
    value = document
    for part in ref[2:].split("/"):
        value = value[part.replace("~1", "/").replace("~0", "~")]
    return value


def main() -> int:
    document = yaml.safe_load(SPEC.read_text(encoding="utf-8"))
    errors: list[str] = []
    if document.get("openapi") != "3.1.0":
        errors.append("OpenAPI version must be 3.1.0")
    if not document.get("servers") or not document["servers"][0]["url"].startswith("https://"):
        errors.append("internal API must use an HTTPS server URL")
    if not document.get("security"):
        errors.append("global workload and execution-context security is required")

    operation_ids: set[str] = set()
    operations = 0
    for path, path_item in document.get("paths", {}).items():
        for method, operation in path_item.items():
            if method.lower() not in {"get", "post", "put", "patch", "delete"}:
                continue
            operations += 1
            operation_id = operation.get("operationId")
            if not operation_id or operation_id in operation_ids:
                errors.append(f"{method.upper()} {path}: missing or duplicate operationId")
            operation_ids.add(operation_id)
            if not operation.get("responses"):
                errors.append(f"{method.upper()} {path}: responses are required")
            for response in operation.get("responses", {}).values():
                ref = response.get("$ref") if isinstance(response, dict) else None
                if ref:
                    try:
                        resolve(document, ref)
                    except (KeyError, TypeError, ValueError):
                        errors.append(f"{method.upper()} {path}: unresolved response ref {ref}")

    def walk(value, location="$"):
        if isinstance(value, dict):
            ref = value.get("$ref")
            if ref:
                try:
                    resolve(document, ref)
                except (KeyError, TypeError, ValueError):
                    errors.append(f"{location}: unresolved ref {ref}")
            for key, child in value.items():
                walk(child, f"{location}.{key}")
        elif isinstance(value, list):
            for index, child in enumerate(value):
                walk(child, f"{location}[{index}]")

    walk(document)
    if operations < 8:
        errors.append(f"expected at least 8 API operations, found {operations}")
    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1
    print(f"OpenAPI validation passed: {operations} operations, local references resolved.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
