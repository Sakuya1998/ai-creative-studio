# Agent Execution Contract v1

Status: **M0.3 frozen baseline**. Changes to required fields or semantics require a new major contract version.

## 1. Ownership

Go is the authority for Job/Workflow state, authorization, lease, fencing, retry, deadline, cancellation and business persistence. Python executes one bounded Agent assignment and reports facts/events. Python MUST NOT schedule Jobs, renew leases, mutate business status, or write Go-owned tables.

Transport: Go transactional Outbox -> RocketMQ -> Python consumer. Python result/events -> RocketMQ -> Go Inbox/consumer. Delivery is at-least-once.

## 2. Command: agent.execution.requested.v1

The command is an immutable execution snapshot. Large content is referenced, never embedded. Provider secrets and unrestricted URLs are forbidden.

```json
{
  "message_id": "uuid",
  "message_type": "agent.execution.requested.v1",
  "schema_version": 1,
  "occurred_at": "2026-12-21T10:00:00Z",
  "producer": "go.workflow",
  "tenant_id": "uuid",
  "workspace_id": "uuid",
  "project_id": "uuid",
  "correlation_id": "uuid",
  "causation_id": "uuid",
  "aggregate": {"type": "job", "id": "uuid", "version": 12},
  "trace_context": {"traceparent": "00-..."},
  "payload": {
    "execution_id": "uuid",
    "workflow_run_id": "uuid",
    "work_item_id": "uuid",
    "job_id": "uuid",
    "job_attempt": 2,
    "lease_id": "uuid",
    "fencing_token": 7,
    "lease_expires_at": "2026-12-21T10:01:00Z",
    "deadline_at": "2026-12-21T10:20:00Z",
    "agent_assignment_id": "uuid",
    "agent_id": "uuid",
    "agent_definition_version_id": "uuid",
    "agent_session_id": "uuid",
    "session_revision": 3,
    "generation_attempt_id": "uuid",
    "execution_mode": "new",
    "resume": null,
    "objective": "Write the requested scene",
    "input_refs": [{"kind": "artifact_version", "id": "uuid"}],
    "output_contract": {"schema_id": "screenplay.scene", "schema_version": 1},
    "resolved_manifest": {
      "role_version_id": "uuid",
      "skill_versions": [{"id": "uuid", "version_id": "uuid"}],
      "tool_grants": [{"tool_id": "uuid", "version_id": "uuid", "grant_id": "uuid"}],
      "prompt_version_id": "uuid",
      "model_policy_id": "uuid",
      "memory_scope": {"workspace_id": "uuid", "project_id": "uuid"},
      "workspace_scope_id": "uuid"
    },
    "limits": {
      "max_steps": 30,
      "max_tool_calls": 40,
      "max_tokens": 50000,
      "max_cost_microusd": 2000000,
      "deadline_seconds": 1200
    },
    "idempotency_key": "job:uuid:logical-execution:v1"
  }
}
```

Required semantics:
- `execution_id` identifies one logical Agent execution; duplicate deliveries MUST NOT create a second logical execution.
- `job_attempt` and `fencing_token` are Go-issued. A new lease attempt gets a strictly greater fencing token.
- `agent_session_id` is stable across technical retries/resumes when continuing the same conversation/session.
- `generation_attempt_id` identifies a creative generation attempt. A deliberate creative redo creates a new ID.
- `resolved_manifest` is immutable for this execution. Updating a Skill/Prompt/Agent definition does not mutate an already accepted command.
- `resume` is null for a new run; for resume it contains `resume_ref`, `input_submission_id`, and `expected_session_revision`.
- `resolved_manifest` and all referenced resources are re-authorized by Go at operation time; the resolved grants are not an authorization bypass.
- Python validates schema, assignment/version availability, deadline and granted capabilities before graph execution. Go remains the authorization authority; Python enforces the signed/resolved grants it receives.

## 3. Runtime events

All events use the common envelope in `event-contracts.md`. Payloads include `execution_id`, `job_id`, `job_attempt`, `fencing_token`, `agent_session_id`, `session_revision`, and a monotonically increasing `event_sequence` within the execution.

| Event | Required payload | Meaning |
|---|---|---|
| `agent.execution.started.v1` | `started_at`, `runtime_instance_id` | Agent execution accepted and started |
| `agent.execution.progressed.v1` | `stage`, `message`, optional `progress_percent` | Ephemeral/progress update; not a Job state transition |
| `agent.execution.input_required.v1` | `interrupt_id`, `resume_ref`, `expires_at`, `question`, `input_schema` | Agent paused for user input; Go records waiting state |
| `agent.execution.artifact_proposed.v1` | `proposal_id`, `artifact_kind`, `content_ref`, `sha256`, `schema_version`, `provenance` | Candidate output for Go validation/persistence |
| `agent.execution.succeeded.v1` | `result_ref`, `usage`, `finished_at` | Agent computation completed; Go decides business transition |
| `agent.execution.failed.v1` | `error`, `usage`, `finished_at` | Execution failed; Go applies retry policy |
| `agent.execution.cancelled.v1` | `reason`, `finished_at` | Agent acknowledged cancellation |

Progress may be coalesced. Terminal events are durable and idempotently consumed. A proposed Artifact is not yet a persisted/approved business Artifact until Go validates and records it.

## 4. Error object

```json
{
  "code": "AGENT_TOOL_TIMEOUT",
  "category": "tool",
  "message": "A permitted tool did not respond before its deadline",
  "retryable": true,
  "diagnostic_id": "uuid",
  "details": {"tool_id": "uuid"}
}
```

Categories: validation, permission, budget, deadline, cancellation, provider, tool, model, checkpoint, transient_infrastructure, internal. User-facing messages must not contain stack traces, secrets, internal hostnames or raw provider responses.

## 5. Cancellation and lease loss

Go publishes `agent.execution.cancelled.v1` with execution/job/fencing identity and reason. Python stops cooperatively and emits cancelled. If lease renewal fails or a higher fencing token is observed, Python MUST stop side effects and checkpoint writes; it MUST NOT self-retry or finalize the Job. Go may discard stale events for state mutation while retaining diagnostics.

## 6. Idempotency and ordering

- Inbox dedupe key: `message_id`; side-effect key: `execution_id + event_type + event_sequence` or a documented domain key.
- Same `execution_id` command redelivery resumes/returns the existing execution, never forks a second execution.
- A stale fencing token cannot mutate accepted Job, Artifact or Session business state.
- Sequence gaps are observable; consumers do not assume global RocketMQ ordering.
- Acknowledgement occurs only after durable inbox/result/checkpoint processing as appropriate.

## 7. Acceptance tests

1. Duplicate command delivery creates one logical execution.
2. Same execution redelivered after process crash restores the same Agent Session.
3. A higher fencing token makes the old worker unable to write checkpoints or emit accepted results.
4. A terminal event is applied once despite duplicate delivery.
5. Artifact proposal with wrong hash/schema/tenant scope is rejected by Go.
6. Provider secrets and unrestricted URLs are rejected by contract validation.
7. Deadline, token, cost, step and tool-call limits stop execution.
8. Client disconnect does not cancel durable execution.
