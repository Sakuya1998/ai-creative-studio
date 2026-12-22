# RocketMQ Event and Command Contracts

Status: **M0.3 frozen baseline**. Normative execution schemas are in [Agent Execution v1](agent-execution-v1.md); versioning and rollout rules are in [Contract Versioning](contract-versioning.md). Durable Go-side processing semantics are specified in [M0.3.7 Inbox/Outbox Persistence Contract](m0.3.7-inbox-outbox-persistence.md). Logical topics, consumer groups, message groups, retries and replay are specified in [M0.3.9 RocketMQ Topology and Operations](m0.3.9-rocketmq-topology-and-operations.md). ADR-0004 is Deferred pending a client/server PoC.

## Envelope

Every message has:
- message_id (UUID), message_type, integer schema_version
- occurred_at (RFC3339 UTC), producer
- tenant_id, workspace_id when applicable
- correlation_id, causation_id
- aggregate: {type, id, version}
- trace_context (W3C traceparent when available)
- payload

Execution-specific payloads carry execution_id, workflow_run_id, work_item_id, job_id, job_attempt, lease_id, fencing_token, agent_assignment_id, agent_definition_version_id, agent_session_id and generation_attempt_id as applicable.

## Initial commands

| Message type | Producer -> consumer | Purpose |
|---|---|---|
| agent.execution.requested.v1 | Go -> Python | Start/resume bounded Agent execution |
| agent.execution.cancelled.v1 | Go -> Python | Stop execution cooperatively |
| agent.execution.resume_requested.v1 | Go -> Python | Resume after Go persisted user input/review |
| provider.task.submit_requested.v1 | Go -> provider worker | Submit governed provider task |
| provider.task.cancel_requested.v1 | Go -> provider worker | Cancel governed provider task |

## Initial events

| Message type | Producer -> consumer | Purpose |
|---|---|---|
| agent.execution.started.v1 | Python -> Go | Execution started |
| agent.execution.progressed.v1 | Python -> Go | Progress signal |
| agent.execution.input_required.v1 | Python -> Go | Interrupt requiring user input |
| agent.execution.artifact_proposed.v1 | Python -> Go | Candidate output proposal |
| agent.execution.succeeded.v1 | Python -> Go | Agent computation completed |
| agent.execution.failed.v1 | Python -> Go | Agent computation failed |
| agent.execution.cancelled.v1 | Python -> Go | Cancellation acknowledged |
| provider.task.accepted.v1 | Provider worker -> Go | Provider accepted submission |
| provider.task.progressed.v1 | Provider worker -> Go | Provider task progress |
| provider.task.completed.v1 | Provider worker -> Go | Provider task completed |
| provider.task.failed.v1 | Provider worker -> Go | Provider task failed |

## Delivery and ordering

- Assume at-least-once delivery.
- Inbox uniqueness is scoped by tenant_id + consumer_name + message_id; business side effects also require domain idempotency keys.
- Canonical payload identity uses SHA-256 over RFC 8785 canonical JSON for the complete validated envelope.
- Acknowledge only after the Go Inbox, business projection and resulting Outbox transaction commits durably.
- Poison messages are quarantined with stable reason codes and audited replay controls.
- Ordering is guaranteed only within a documented aggregate/message group; consumers validate aggregate version and execution event sequence.
- Stale fencing-token events may be retained for diagnostics but cannot mutate accepted business state.
- Do not put secrets, provider credentials or unrestricted file URLs in messages.
- Schema changes follow [Contract Versioning](contract-versioning.md).

## Ownership reminder

The logical topic names and tag/group mappings are frozen, but RocketMQ-specific FIFO, retry, DLQ and client behavior are not accepted until ADR-0004's PoC gate passes.
