# ADR-0004: RocketMQ for Asynchronous Execution

- Status: Proposed
- Date: 2026-12-21

## Decision

Use RocketMQ for asynchronous commands/events between Go and Python, with versioned envelopes, transactional Outbox, idempotent consumers, Inbox/deduplication, dead-letter handling, and trace propagation.

## Consequences

Assume at-least-once delivery. Scope ordering guarantees explicitly. Broker messages are transport, not system of record.