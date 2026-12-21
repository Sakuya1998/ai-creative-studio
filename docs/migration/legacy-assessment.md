# Legacy Repository Assessment

Source: https://github.com/Sakuya1998/ai-content-platform

This is a historical assessment snapshot, not a statement about the current default branch. Re-run checks against a pinned commit before migrating code.

## Previously observed architecture

- Go application under apps/control.
- Python runtime under apps/runtime/agent_runtime.
- SQL migrations under infra/migrations/migrations.
- RocketMQ reliability patterns including Inbox/Outbox, leases, heartbeat, and fencing.
- Prompt versioning/governance with schema validation and content hashes.
- LangChain model integrations and LangGraph workflows.
- Novel/content workflows were mostly deterministic graph/pipeline implementations, not a general autonomous Agent harness.
- Python project declared Python >=3.14 and LangGraph/LangChain dependencies; Deep Agents was absent in the inspected snapshot.

## Previously observed risks

- Multiple Python modules appeared to contain invalid except syntax.
- Imports referenced a memory access package absent from the inspected tree.
- Root CI/scripts appeared inconsistent with project and lockfile locations.
- A dedicated Python runtime Dockerfile was not evident.
- Readiness checks may not have validated all required dependencies.
- Embedding dimension assumptions appeared fixed in memory paths.
- Checkpoint identity appeared coupled to project/workflow context and needed explicit Agent Session scope.
- Scheduler/reliability responsibilities were split across Go and Python.

These findings must be verified against a commit SHA; do not copy defects into the new repository.

## Reuse candidates after revalidation

Go API/auth/domain patterns; RocketMQ Outbox/Inbox/lease/fencing patterns; prompt governance/version pinning; provider abstraction and usage/cost tracking; migration conventions and observability.

## Redesign candidates

Python packaging/runtime layout; workflow orchestration ownership; memory scope and embedding metadata; checkpoint identity; CI/CD, Dockerfiles, dev scripts, readiness.

## Next step

Pin legacy SHA; run Go tests/vet and Python compile/lint/type/test; inspect migrations, APIs, contracts, and deployment config; produce file-level migration matrix with dependencies, tests, license, and decision.