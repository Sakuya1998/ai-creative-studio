# ADR-0010: Central Provider Governance

- Status: Accepted
- Date: 2026-12-21

## Decision

Go governs provider credentials, routing, allowlists, budget, quota, usage, billing, and long-running Provider Task lifecycle. Adapters may run in Go or constrained workers based on SDK ecosystem, but cannot create a second scheduler.

## Consequences

Provider tasks require idempotent submission, webhook/poll reconciliation, cost accounting, and asset import. Secrets never enter Agent prompts/messages.