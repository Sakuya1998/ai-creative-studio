# Engineering Standards

## General

- Keep domain logic independent of transport and provider SDKs.
- Prefer explicit interfaces and typed contracts over generic maps.
- Validate external inputs and structured model outputs.
- Make side effects idempotent and observable.
- Use UTC timestamps and opaque IDs.
- Never commit secrets, personal data, or production dumps.
- Document security-sensitive decisions and threat assumptions.

## Go

- Keep HTTP handlers thin; domain services own business rules.
- Use context cancellation and bounded I/O timeouts.
- Use structured logging and trace propagation.
- Wrap errors with stable domain codes; do not leak internals.
- Keep SQL migrations deterministic and reviewed.
- Use transactional Outbox for events tied to state changes.
- Test transitions, authorization, concurrency, idempotency.

## Python

- Pin supported Python/dependencies in project metadata and lockfile.
- Separate graph code from transport, persistence, provider adapters.
- Use typed state and validated input/output schemas.
- Make tool side effects explicit and idempotent.
- Bound graph steps, tokens, tool calls, wall time, concurrency.
- Persist checkpoints at documented recovery boundaries.
- Test resume, interrupts, cancellation, permission failures, stale fencing.

## Contracts

Version API/event schemas. Add compatibility fixtures and consumer tests. Do not expose graph node names as public API. Use documented state machines, not arbitrary status strings.

## Documentation

Significant architectural changes require ADR. Update diagrams/contracts when ownership changes. Mark proposals versus accepted decisions. Every milestone has measurable acceptance criteria.