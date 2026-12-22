SHELL := /bin/bash

.PHONY: help fmt lint test validate validate-contracts validate-openapi check-contract-drift test-contracts-go test-contracts-python test-contracts

help:
	@printf "%s\n" "Targets:" "  validate              Validate repository structure and required architecture docs" "  validate-contracts    Validate JSON contract schemas and fixtures" "  validate-openapi      Parse and validate internal OpenAPI references" "  check-contract-drift  Compare event schema fields with Go/Python typed models" "  test-contracts-go     Run Go contract conformance tests" "  test-contracts-python Run Python contract conformance tests" "  test-contracts        Run all contract validation and conformance checks"

validate:
	@test -f README.md
	@test -f AGENTS.md
	@test -f docs/architecture/architecture-rfc.md
	@test -f docs/architecture/go-python-boundary.md
	@test -f docs/domain/creative-domain-model.md
	@test -f docs/database/schema-overview.md
	@test -f docs/contracts/event-contracts.md
	@test -f docs/adr/README.md
	@echo "Architecture baseline files are present."

validate-contracts:
	python tools/validate_contracts.py

validate-openapi:
	python tools/validate_openapi.py

check-contract-drift:
	PYTHONPATH=apps/agent-engine/src python tools/check_contract_drift.py

test-contracts-go:
	cd apps/control && go test ./...

test-contracts-python:
	cd apps/agent-engine && python -m pip install -e '.[dev]' && PYTHONPATH=src pytest -q

test-contracts: validate-contracts validate-openapi test-contracts-go test-contracts-python check-contract-drift
