# RocketMQ Event and Command Contracts

## Envelope

Every message has message_id, message_type, schema_version, occurred_at, producer, tenant_id/workspace_id when applicable, correlation_id, causation_id, aggregate_type/id, payload, and trace_context.

Execution messages additionally carry workflow_run_id, work_item_id, job_id, agent_assignment_id, agent_definition_version_id, agent_session_id, deadline, attempt, and fencing_token as applicable.

## Initial commands

- agent.execution.requested.v1
- agent.execution.cancelled.v1
- agent.execution.resume_requested.v1
- provider.task.submit_requested.v1
- provider.task.cancel_requested.v1

## Initial events

- agent.execution.started.v1
- agent.execution.progressed.v1
- agent.execution.input_required.v1
- agent.execution.artifact_proposed.v1
- agent.execution.succeeded.v1
- agent.execution.failed.v1
- agent.execution.cancelled.v1
- provider.task.accepted.v1
- provider.task.progressed.v1
- provider.task.completed.v1
- provider.task.failed.v1

## Delivery

Assume at-least-once. Consumers persist message_id or domain idempotency key before side effects. Acknowledge only after durable processing. Poison messages use dead-letter handling with alert/replay controls. Ordering is only within documented aggregate/message group.

## Fencing and compatibility

State-changing Agent events include job_id and fencing_token. Go validates current lease; stale events may be retained for diagnostics but cannot mutate accepted state. Never silently change published schema meaning. Add optional fields compatibly; breaking changes get new versions. Do not put secrets or unrestricted file URLs in messages.