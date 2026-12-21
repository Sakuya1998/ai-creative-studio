# Agent Runtime Contracts

## Execution request

Versioned request includes execution/message IDs; tenant/workspace/project; workflow_run/work_item/job; agent assignment and pinned definition version; agent_session and optional checkpoint reference; task/objective/input references/output contract; resolved Role/Skill/Tool grants and prompt version; memory/workspace scope; model policy and token/cost/step/deadline limits; idempotency/correlation IDs; fencing token.

Never include provider secrets. Large files are references, not embedded payloads.

## Runtime events

Agent Engine emits started, progress, input-required, artifact-proposed, succeeded, failed, and cancelled events. Include execution identifiers, event sequence, timestamp, trace context, and fencing token. Artifact proposals include content or authorized content reference, schema version, checksum, and provenance.

## Human interrupt

Python checkpoints and emits input-required with an opaque scoped expiring resume reference. Go records business waiting state and presents the question. User response is stored by Go; resume command restarts graph. Resume reference is not an authorization substitute.

## Error taxonomy

Validation, permission, budget, deadline, cancellation, provider, tool, model, checkpoint, transient infrastructure, internal. Include stable diagnostic code and retryable flag. Never expose stack traces/secrets to users.

## Streaming

Tokens/progress are ephemeral signals. Persist meaningful milestones and final outputs. Client disconnect does not implicitly cancel durable work.