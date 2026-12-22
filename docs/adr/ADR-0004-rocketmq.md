# ADR-0004: RocketMQ for Asynchronous Execution

- Status: **Deferred — M1 broker implementation gate**
- Date: 2026-12-21
- Owner: Platform Engineering

## Context

The platform needs asynchronous Go-to-Python Agent commands, Python-to-Go execution events, and Go-governed Provider Task commands/events. Delivery must tolerate duplicates and outages, preserve per-aggregate ordering where required, support retry exhaustion/DLQ and permit audited replay.

RocketMQ is the selected candidate transport, but the repository has not yet pinned the exact server deployment, Go/Python client versions, or demonstrated FIFO/message-group, acknowledgement, retry and DLQ behavior under fault injection.

## Decision

Defer final acceptance of RocketMQ until an executable compatibility PoC proves the required semantics against the exact target server and clients. The logical message contract is frozen in [M0.3.9](../contracts/m0.3.9-rocketmq-topology-and-operations.md): four isolated versioned topics, stable consumer groups, aggregate-scoped message groups, at-least-once delivery, bounded retry, DLQ/quarantine and audited replay.

RocketMQ remains the preferred candidate; M1 must not ship a production broker adapter or claim ordering/retry guarantees until the PoC gate passes. If the required guarantees cannot be demonstrated, revise this ADR and evaluate an alternative transport before implementation.

## Required evidence

1. FIFO topic and per-message-group ordering under parallel consumers.
2. ACK/redelivery behavior after process termination around DB commit and broker ACK.
3. Retry exhaustion and DLQ routing/replay.
4. Tag filtering and subscription behavior.
5. TLS/authentication, rotation and reconnect behavior.
6. Producer send timeout and duplicate publish behavior.
7. Message size, group-key length, retention and quota limits.
8. Lag, retry and DLQ metrics plus operator runbook.

## Consequences

- M0 froze transport-independent delivery and recovery semantics. The clean M1 baseline can proceed while Platform Engineering runs the broker PoC. See the [M0 Acceptance Report](../development/m0-acceptance-report.md).
- Inbox/Outbox and fencing remain mandatory regardless of transport.
- M1 broker implementation is blocked on PoC evidence and this ADR's acceptance.
