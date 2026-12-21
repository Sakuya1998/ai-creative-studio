# Workflow and Job Contract v1

Status: **M0.3 frozen baseline**.

## 1. Ownership

Go exclusively owns Workflow Definition/Run, Work Item, Job, scheduling, lease, heartbeat, fencing, retry, timeout, cancellation, approval and business transitions. Python reports Agent execution facts; it does not write Job state.

## 2. State machines

Workflow Run:
- draft -> queued -> running
- running -> waiting_input | waiting_review | partially_completed | completed | failed | cancelled
- waiting_input -> queued | cancelled | failed
- waiting_review -> queued | cancelled | failed
- partially_completed -> running | completed | failed | cancelled

Work Item:
- pending -> ready -> queued -> running
- running -> waiting_input | waiting_review | succeeded | failed | cancelled
- waiting_input/waiting_review -> ready | cancelled | failed
- failed -> ready only through an explicit retry/reopen policy
- pending/ready/queued -> cancelled or skipped where allowed

Job:
- queued -> leased -> running
- leased/running -> retry_wait | succeeded | failed | cancelled | expired
- retry_wait -> queued
- expired -> queued only after Go reconciliation and a new lease/fencing token
- succeeded/failed/cancelled are terminal and immutable; expired is a reconciliation state, not a terminal business result. A new logical operation requires a new Job.

All transitions are Go commands with actor, reason, expected version and audit record. Python events are inputs to Go transition logic, not direct state setters.

## 3. Lease and fencing

- Go issues lease_id, owner/runtime identity, expires_at and monotonically increasing fencing_token.
- Heartbeat is sent to Go lease endpoint or a Go-owned control channel; Python cannot extend lease by writing SQL.
- Each heartbeat and state-changing event carries job_id, lease_id, fencing_token.
- Go accepts a mutation only if lease is current, unexpired, token matches, execution identity matches and expected aggregate version is valid.
- Lease expiry does not prove the old process stopped. Fencing prevents stale workers from committing after a replacement starts.
- Agent Engine stops work on lease loss and cannot self-acquire a replacement lease.

## 4. Retry taxonomy

| Kind | Job / execution identity | Agent Session | Generation Attempt |
|---|---|---|---|
| MQ redelivery | Same | Same | Same |
| Runtime process restart / technical retry | Same logical execution; new lease attempt/token | Same | Same |
| Provider transport retry within same provider task | Same ProviderTask idempotency identity; reconcile unknown submission | Same Agent Session if same execution | Same |
| User requests creative regeneration | New Job and Execution | New by default | New |
| User requests continue/refine in same conversation | New Job/Execution | Same, new session revision | New only if it creates a new generated deliverable |

Retry policy is stored and evaluated by Go. Unknown provider submission outcomes must be reconciled before resubmitting if duplicate billing or side effects are possible.

## 5. Cancellation and timeout

Go persists cancellation intent before publishing cancellation command. Python cancellation is cooperative and must be bounded by a grace period. If no acknowledgement arrives, Go marks the worker/lease unhealthy and fences it; business outcome follows explicit reconciliation policy. Deadline is absolute UTC timestamp in command; Python may enforce a local timer but Go remains authoritative.

## 6. Human input/review

Waiting states are business states owned by Go. Python interrupt/checkpoint is an implementation detail. Go persists InputRequest, InputSubmission, Review and Approval records; only then may it publish a resume command.

## 7. Required Job fields

`job_id`, tenant/workspace/project, workflow_run_id, work_item_id, job_type, status, priority, scheduled_at, deadline_at, attempt, max_attempts, lease_id, lease_owner, lease_expires_at, fencing_token, idempotency_key, correlation_id, causation_id, last_error_code, aggregate_version, created_at, updated_at.

## 8. Acceptance tests

Concurrent scheduler race; lease expiry and replacement; stale worker result rejected; duplicate terminal event; cancel before delivery; cancel while running; timeout; retry budget exhausted; expired Job reconciliation; waiting input/review resume; terminal-state immutability; idempotent provider submission reconciliation.
