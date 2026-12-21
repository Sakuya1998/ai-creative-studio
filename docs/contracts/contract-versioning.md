# Cross-Service Contract Versioning

## Status

M0.3 baseline.

## Rules

1. Every RocketMQ message has `message_type` and integer `schema_version`; `message_type` includes the explicit major suffix, e.g. `agent.execution.requested.v1`, and `schema_version` is the machine-readable major version (1).
2. HTTP internal APIs use `/internal/v1`; breaking changes use `/internal/v2`.
3. Adding optional fields with safe defaults is backward compatible. Removing/renaming fields, changing meaning, tightening accepted values, or changing idempotency semantics is breaking.
4. Consumers ignore unknown optional fields but reject unknown required semantics and unsupported major versions.
5. Producers publish only versions supported by the deployment compatibility matrix.
6. Rollout order: deploy backward-compatible consumers first, then producers; for breaking changes deploy dual-read/dual-publish or explicit translation, then retire old version after drain.
7. Persist the schema version with inbox/outbox records and execution snapshots.
8. Contract fixtures and compatibility tests are mandatory in both Go and Python CI.

## Canonical envelope

```json
{
  "message_id": "uuid",
  "message_type": "agent.execution.requested.v1",
  "schema_version": 1,
  "occurred_at": "RFC3339 UTC timestamp",
  "producer": "service-name",
  "tenant_id": "uuid",
  "workspace_id": "uuid",
  "correlation_id": "uuid",
  "causation_id": "uuid",
  "aggregate": {"type": "job", "id": "uuid", "version": 1},
  "trace_context": {"traceparent": "W3C traceparent"},
  "payload": {}
}
```

## Idempotency

- `message_id` deduplicates transport delivery.
- Domain idempotency keys deduplicate logical side effects.
- Inbox records are committed before acknowledging durable processing.
- Outbox records are inserted in the same DB transaction as the business state change.
- Retention must exceed the maximum redelivery/replay window; replay tooling must preserve original message identity or explicitly create a replay identity with causation linkage.

## Contract test vectors

Maintain language-neutral JSON fixtures under `packages/contracts/fixtures/{event-type}/vN/`. Validate required fields, enums, formats, compatibility, unknown optional fields, invalid payload rejection and representative maximum payload size.
