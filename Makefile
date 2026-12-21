SHELL := /bin/bash

.PHONY: help fmt lint test validate validate-contracts

help:
	@printf "%s\\n" "Targets:" "  validate            Validate repository structure and required architecture docs" "  validate-contracts  Validate JSON contract schemas and fixtures"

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
