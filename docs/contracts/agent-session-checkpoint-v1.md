# Agent Session and Checkpoint Contract v1

Status: **M0.3 frozen baseline; checkpoint metadata conformance added in M0.3.4**. See [M0.3.4 Session/Checkpoint Conformance](m0.3.4-session-checkpoint-conformance.md) and the canonical schema `packages/contracts/jsonschema/agent.session.checkpoint.v1.schema.json`.

## 1. Separate identities

| Identity | Owner | Lifetime / purpose |
|---|---|---|
| `workflow_run_id` | Go | One business workflow execution |
| `work_item_id` | Go | One business unit of work |
| `job_id` | Go | One scheduler-managed unit; lease/retry/cancel |
| `execution_id` | Go | One logical Agent execution request; stable across technical redelivery |
| `generation_attempt_id` | Go | One creative generation attempt; new ID for deliberate regeneration |
| `agent_assignment_id` | Go | Agent's role/capability assignment in a team |
| `agent_session_id` | Go | Durable conversational/working thread for an assignment |
| `thread_id` | Python adapter | LangGraph thread identity; exactly the stable `agent_session_id` |
| `checkpoint_id` / `checkpoint_ns` | LangGraph | Internal checkpoint coordinates |

Never use `project_id`, `job_id`, RocketMQ `message_id`, or a transient worker ID as LangGraph `thread_id`.

## 2. Session rules

- Go creates and authorizes Agent Sessions and owns their business metadata/status.
- One session belongs to a tenant, workspace, project and agent assignment. It is not shared across tenants or assignments.
- Technical retries and human resumes continue the same session, subject to revision and fencing checks.
- A deliberate creative regeneration creates a new Generation Attempt and, by default, a new Agent Session. An explicit "continue this conversation" action may resume an existing session.
- Parallel alternatives (A/B/C) use separate sessions/branches unless a future branch contract is introduced. Do not concurrently mutate one LangGraph thread.
- Session revision is monotonically increased by Go when accepting a new logical turn/resume. Python receives the expected revision and cannot increment the business revision itself.

## 3. Checkpoint metadata

Every checkpoint write is associated with:
- tenant_id, workspace_id, project_id
- agent_id, agent_assignment_id, agent_definition_version_id
- agent_session_id, thread_id, checkpoint_ns, checkpoint_id, parent_checkpoint_id
- source workflow_run_id, work_item_id, job_id, execution_id
- job_attempt, fencing_token, session_revision
- created_at, runtime_version, graph_version, state_schema_version

The canonical metadata record is validated by `agent.session.checkpoint.v1.schema.json` and shared Go/Python typed models. The schema validates field shape; adapters additionally enforce `thread_id == agent_session_id` and authorize the current execution grant/fencing/session revision against Go state.

## 4. Write authorization and fencing

Python's checkpoint database role is restricted to the checkpoint schema. Before writes, the runtime validates the execution lease through a Go-issued short-lived execution grant or a Go lease-validation endpoint. The grant binds tenant, session, execution, job, fencing token, expiry and allowed operations.

Checkpoint adapter rejects:
- expired execution grant;
- fencing token lower than the latest accepted token for the session/job scope;
- mismatched tenant/workspace/project/session;
- session revision mismatch;
- checkpoint namespace outside the assignment's allowed namespace.

Go remains the authority for Job lease and session business state. The checkpoint store is not a second scheduler.

## 5. Resume protocol

1. Agent emits `input_required` with opaque, expiring `resume_ref`.
2. Go validates the event and records a business InputRequest / waiting state.
3. User response is validated and persisted by Go as InputSubmission.
4. Go issues `agent.execution.resume_requested.v1` referencing the same session, expected session revision, input submission and resume_ref.
5. Python validates the grant and resume_ref, loads the checkpoint and resumes the graph.
6. Go accepts resulting events only if current fencing/session revision checks pass.

A resume_ref is a lookup handle, not an authorization credential. It must be opaque, tenant-scoped, expiring, single-use or explicitly replay-safe, and never accepted without a valid execution grant.

## 6. Data ownership

- Go owns Session metadata, membership, status, retention policy and user-visible conversation/input records.
- Python owns graph checkpoint payloads and runtime-local state only.
- Durable Memory is a Go service/API. Checkpoint state is not automatically promoted to long-term memory.
- Artifact content and files live in Workspace/Object Storage under Go authorization; checkpoint state should store references, not large binary payloads.

## 7. Acceptance tests

Session isolation across tenants/projects/assignments; stable thread across technical retry; new session for creative regeneration; resume after process restart; reject expired resume_ref; reject stale fencing token; reject wrong session revision; reject concurrent mutation of one thread; verify Go DB role cannot write checkpoint tables and Python DB role cannot write business tables.
