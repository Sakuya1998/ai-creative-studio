# Go / Python Responsibility Boundary

## Go Platform owns

- Authentication, users, tenants, memberships, RBAC, API keys.
- Workspace and Creative Project lifecycle, briefs, team assignments.
- Role, Skill, Agent Definition/Version, Tool Definition/Version registries.
- Workflow definitions/runs, work items, approvals, business transitions.
- Job scheduling, queueing, leases, heartbeats, fencing, retries, cancellation, deadlines.
- Provider configuration, secret references, routing, budgets, quotas, billing, Provider Task lifecycle.
- Artifact/Asset metadata, versions, ACL, source mappings, feedback, reviews.
- Durable Memory API and policy; Workspace API and object authorization.
- Outbox/Inbox, audit, notifications, usage aggregation.

## Python Agent Engine owns

- Deep Agents harness and Agent construction from version-pinned assignments.
- LangGraph State, nodes, edges, subagents, planning, interrupts, resume, streaming.
- Agent-local context assembly and short-lived working memory.
- LangGraph checkpoints and Agent Session execution metadata.
- Skill loading and execution policy enforcement.
- Model/tool adapter orchestration through governed interfaces.
- Runtime tracing and structured execution events.

## Prohibitions

Python MUST NOT become the source of truth for Workflow Run or Job state, implement business lease/retry/fencing, write Go-owned business tables, access provider credentials outside approved mechanisms, mount unrestricted host storage, or invoke unregistered tools.

Go MUST NOT reimplement LangGraph checkpoint internals, depend on Python graph node names as business state, embed profession-specific reasoning in API/scheduler, or treat prompts as business authorization policy.

## Cross-boundary contract

Commands/events carry tenant_id, workspace_id, project_id, workflow_run_id, work_item_id, job_id, agent_assignment_id, agent_definition_version_id, correlation_id, causation_id, deadline, and fencing_token as applicable. Go validates lease/fencing before accepting state-changing results.

## Persistence

Shared PostgreSQL infrastructure is acceptable. Go writes business schemas; Python writes checkpoint schema only. Python obtains business context through authenticated APIs, not direct SQL.