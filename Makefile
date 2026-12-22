SHELL := /bin/bash

.PHONY: help fmt lint test validate validate-contracts validate-openapi check-contract-drift install-contracts-python test-contracts-go verify-go-modules test-contracts-python test-contracts

help:
	@printf "%s\n" "Targets:" "  validate              Validate repository structure and required architecture docs" "  validate-contracts    Validate JSON contract schemas and fixtures" "  validate-openapi      Parse and validate internal OpenAPI references" "  check-contract-drift  Compare event schema fields with Go/Python typed models" "  install-contracts-python Install pinned Python contract dependencies" "  test-contracts-go     Run Go contract conformance tests" "  verify-go-modules     Verify downloaded Go module checksums" "  test-contracts-python Run Python contract conformance tests" "  test-contracts        Install dependencies and run all contract checks"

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

install-contracts-python:
	python -m pip install -r apps/agent-engine/requirements.lock

test-contracts-go:
	cd apps/control && go test ./...

verify-go-modules:
	cd apps/control && go mod verify

test-contracts-python:
	cd apps/agent-engine && PYTHONPATH=src pytest -q

test-contracts:
	$(MAKE) install-contracts-python
	$(MAKE) validate-contracts
	$(MAKE) validate-openapi
	$(MAKE) test-contracts-go
	$(MAKE) verify-go-modules
	$(MAKE) test-contracts-python
	$(MAKE) check-contract-drift
