# Agent Engine Design

## Layers

- Agent Definition: platform-managed executable configuration and immutable version.
- Agent Assignment: project/team binding to a Role, scope, and version-pinned capabilities.
- Agent Factory: resolves Agent, model policy, Skills, Tools, memory scope, and graph factory.
- Deep Agents: planning, task decomposition, subagents, filesystem/context middleware.
- LangGraph: state graph execution, transitions, interrupts, streaming, checkpoints.
- LangChain integrations: model clients, messages, prompts, structured output, tool interfaces.
- Platform adapters: authenticated Memory, Workspace, Provider, and Tool interfaces.
- Transport adapter: consumes commands and emits execution events.

## Lifecycle

1. Validate command schema/version and job lease.
2. Resolve immutable Agent, Skill, Tool, and Prompt versions.
3. Create/resume Agent Session using stable session identity.
4. Load scoped instructions/context; treat retrieved content as untrusted.
5. Execute with bounded steps, token/cost budget, tool allowlist, and deadline.
6. Emit progress, input-required, artifact proposal, and terminal events.
7. Persist checkpoint at documented recovery boundaries.
8. Stop on cancellation, deadline, budget exhaustion, or lease loss.

## Identity and checkpoint scope

Use stable agent_session_id or workflow_run_id as LangGraph thread identity, not project_id or ephemeral job_id. Keep tenant/workspace/project, agent_id, agent_session_id, thread_id, checkpoint namespace/id, source job, and fencing token separate. A later Job may resume the same Agent Session; a creative attempt may intentionally start a new session/branch.

## State and context

Graph State contains execution-relevant variables and references. Large documents/media remain in Workspace/Knowledge services. Retrieve only relevant source segments, Story Bible facts, prior context, and approved decisions with provenance and token budgets. Never inject an entire novel by default.

## Limits and tests

Enforce max graph steps, wall-clock deadline, token budget, tool calls, concurrency, and tenant spend. Test transitions, resume, interrupts, duplicate commands, permission denial, budget enforcement, malformed outputs, cancellation, and stale fencing rejection.