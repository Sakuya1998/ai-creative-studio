# Agent Runtime Contracts

Status: **M0.3 baseline; M0.3.1 event, M0.3.2 command, M0.3.3 cross-language models, M0.3.4 session/checkpoint and M0.3.5 typed event conformance assets added**. Normative contracts:
- [Agent Execution v1](agent-execution-v1.md)
- [M0.3.1 Agent Execution Event Conformance](m0.3.1-agent-execution-conformance.md)
- [M0.3.2 Agent Execution Command Conformance](m0.3.2-agent-command-conformance.md)
- [M0.3.3 Cross-Language Models](m0.3.3-cross-language-models.md)
- [Agent Session and Checkpoint v1](agent-session-checkpoint-v1.md)
- [M0.3.4 Session/Checkpoint Conformance](m0.3.4-session-checkpoint-conformance.md)
- [M0.3.5 Event Typed Models and Drift Detection](m0.3.5-event-typed-models.md)
- [Workflow and Job v1](workflow-job-contract-v1.md)
- [Tool, Workspace and Memory v1](tool-workspace-memory-v1.md)
- [Cross-Service Contract Versioning](contract-versioning.md)

## Boundary

Go owns business authorization, Workflow/Job state, scheduling, leases, heartbeat, fencing, retry, cancellation, deadline, ProviderTask lifecycle, Artifact metadata and durable Memory/Workspace policy. Python owns Deep Agents/LangGraph execution internals and checkpoint payloads only.

## Execution request

Go sends an immutable, version-pinned `agent.execution.requested.v1` command. Its strict schema is `packages/contracts/jsonschema/agent.execution.requested.v1.schema.json`. Go and Python typed models are under `apps/control/internal/contracts` and `apps/agent-engine/src/agent_engine/contracts`. Both runtimes validate the same canonical schemas and shared fixtures.

The command contains execution/job/session identities, current fencing token, deadline, objective, typed input references, output schema, closed-world resolved Role/Skill/Tool grant/Prompt/Model policy references, scoped Memory/Workspace references and resource budgets. Large files are references. Provider secrets, bearer tokens and arbitrary endpoints are forbidden.

The manifest contains identifiers and declared operations, not credentials. Go re-authorizes every resource operation; a manifest grant is not a bearer credential.

## Runtime events

Python emits started, progressed, input_required, artifact_proposed, succeeded, failed and cancelled events. Each event has a strict Go/Python typed payload model selected by `message_type`. The common payload identity includes execution/job/lease/fencing/session identity and a monotonically increasing event_sequence.

The canonical JSON Schema and shared fixtures remain the wire-level authority. `tools/check_contract_drift.py` compares top-level payload properties with both language models. CI runs schema/fixture validation, Go tests, Python tests and drift detection.

Go validates current lease, fencing, aggregate version and resource scope before applying business transitions. An Artifact proposal is not a persisted Artifact until Go validates and records it. Progress events do not directly change Job status.

## Session and checkpoint

Go owns Agent Session business state and revision. Python owns graph checkpoint payloads. The canonical checkpoint metadata schema is `packages/contracts/jsonschema/agent.session.checkpoint.v1.schema.json`; both language models and tests consume its fixtures. LangGraph `thread_id` MUST equal stable `agent_session_id`. Checkpoint writes require current Go-issued execution authorization and matching fencing token/session revision. A stale worker must stop writes; it cannot update Go business state or self-issue a lease.

## Human interrupt and resume

Python checkpoints and emits input_required with an opaque, scoped, expiring resume_ref. Go records InputRequest and waiting business state. User response is validated and persisted by Go; Go then issues a resume command for the same Agent Session with expected session revision and input submission ID. A resume_ref is not an authorization credential.

## Error taxonomy

Validation, permission, budget, deadline, cancellation, provider, tool, model, checkpoint, transient infrastructure, internal. Include stable diagnostic code and retryable flag. Never expose stack traces or secrets to users.

## Streaming

Tokens/progress are ephemeral signals. Persist meaningful milestones and final outputs. Client disconnect does not implicitly cancel durable work.

## Idempotency

MQ delivery is at-least-once. Transport dedupe uses message_id; logical execution dedupe uses execution_id; tool/provider side effects require domain idempotency keys. Technical retry keeps logical execution and Agent Session identity while Go issues a new lease/fencing token. Creative regeneration creates a new Generation Attempt and a new Agent Session by default.
