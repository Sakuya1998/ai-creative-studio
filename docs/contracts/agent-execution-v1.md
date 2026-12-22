# Agent Execution Contract v1

Status: **M0.3 frozen baseline; command and event conformance assets are being completed in M0.3.1/M0.3.2.** Changes to required fields or semantics require a new major contract version.

## 1. Ownership

Go is the authority for Job/Workflow state, authorization, lease, fencing, retry, deadline, cancellation and business persistence. Python executes one bounded Agent assignment and reports facts/events. Python MUST NOT schedule Jobs, renew leases, mutate business status, or write Go-owned tables.

Transport: Go transactional Outbox -> RocketMQ -> Python consumer. Python result/events -> RocketMQ -> Go Inbox/consumer. Delivery is at-least-once.

## 2. Command: agent.execution.requested.v1

The command is an immutable execution snapshot. Large content is referenced, never embedded. Provider secrets, bearer tokens, arbitrary endpoints and unrestricted URLs are forbidden. The strict schema is `packages/contracts/jsonschema/agent.execution.requested.v1.schema.json`.

The envelope identifies the producer, tenant/workspace, correlation and aggregate revision. The payload contains:
- execution/workflow/work-item/job and lease/fencing identities;
- Agent assignment, immutable Agent definition version, stable Agent Session and Generation Attempt;
- `execution_mode` plus a mode-specific `resume` object;
- objective, typed input references and registered output schema/version;
- closed-world `resolved_manifest` with Role/Skill/Tool grant/Prompt/Model policy version references and explicit Memory/Workspace scope;
- bounded step/tool/token/cost/deadline limits and logical idempotency key.

The resolved manifest contains references, not credentials or executable endpoint configuration. Go re-authorizes every resource operation; Python cannot treat a manifest grant as an authorization bypass.

### New and resume semantics

- `new` requires `resume=null`.
- `resume` requires `resume_ref`, `input_submission_id` and `expected_session_revision`.
- User input is persisted and authorized by Go before resume is issued.
- A technical retry preserves logical execution/session identity but receives a new lease/fencing token.
- Creative regeneration creates a new Generation Attempt and normally a new Agent Session.

## 3. Runtime events

All events use the common envelope in `event-contracts.md`. Payloads include execution/job/lease/fencing/session identity and monotonically increasing `event_sequence`. The event schema enforces event-specific required fields and rejects unknown payload fields.

| Event | Required payload | Meaning |
|---|---|---|
| `agent.execution.started.v1` | `started_at`, `runtime_instance_id` | Agent execution accepted and started |
| `agent.execution.progressed.v1` | `stage`, `message`, optional `progress_percent` | Progress update; not a Job state transition |
| `agent.execution.input_required.v1` | `interrupt_id`, `resume_ref`, `expires_at`, `question`, `input_schema` | Agent paused for user input |
| `agent.execution.artifact_proposed.v1` | `proposal_id`, `artifact_kind`, `content_ref`, `sha256`, `schema_version`, `provenance` | Candidate output for Go validation |
| `agent.execution.succeeded.v1` | `result_ref`, `usage`, `finished_at` | Agent computation completed |
| `agent.execution.failed.v1` | `error`, `finished_at` | Execution failed; Go applies retry policy |
| `agent.execution.cancelled.v1` | `reason`, `finished_at` | Agent acknowledged cancellation |

A proposed Artifact is not persisted/approved until Go validates and records it.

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

Go publishes cancellation with execution/job/fencing identity and reason. Python stops cooperatively and emits cancelled. If lease renewal fails or a higher fencing token is observed, Python MUST stop side effects and checkpoint writes; it MUST NOT self-retry or finalize the Job. Go may discard stale events for state mutation while retaining diagnostics.

## 6. Idempotency and ordering

- Inbox dedupe key: `message_id`; side-effect key: `execution_id + event_type + event_sequence` or a documented domain key.
- Same `execution_id` command redelivery restores/returns the existing execution, never forks a second execution.
- A stale fencing token cannot mutate accepted Job, Artifact or Session business state.
- Sequence gaps are observable; consumers do not assume global RocketMQ ordering.
- Acknowledgement occurs only after durable inbox/result/checkpoint processing as appropriate.
