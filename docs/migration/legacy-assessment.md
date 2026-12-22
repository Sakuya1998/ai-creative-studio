# Legacy Repository Assessment

## Audited source snapshot

- Repository: https://github.com/Sakuya1998/ai-content-platform
- Audited ref: `main`
- Pinned commit: `8689bf262d59c743753af14175e40df5623dc258`
- Commit date: 2026-10-29
- Complete tree: 623 blobs (189 Go control files, 242 Python runtime files, 43 migration assets; 52 Go test files and 114 Python test files).

The audit is recorded in [M0.2 Audit Report](m0.2-audit-report.md). This is source inspection, not a claim that the legacy project builds: Go tests, Python compile/lint/tests and container builds were not executed in a local checkout.

## Executive assessment

Do not wholesale migrate. Keep the legacy repository as a read-only reference. Selectively reuse proven Go modular-monolith patterns, messaging reliability patterns, prompt governance, provider capability validation and artifact integrity mechanics after tests and security review.

Rebuild the Python Agent Engine boundary, Go-owned Job lifecycle, checkpoint/session identity, Memory/Workspace interfaces, Creative domain and CI/deployment toolchain.

## Verified blockers at the pinned SHA

1. Python `execution/worker.py` contains invalid exception-handler syntax.
2. Multiple novel modules import `workflows/novel/memory/*`, but the complete pinned tree contains no such package.
3. CI runs root-level uv commands although the Python project and lockfile live under `apps/runtime/`; CI references a runtime Dockerfile that is absent from the pinned tree.
4. Deployment validation references root Docker/Compose paths that do not match tracked `infra/docker/` files.
5. Runtime `/readyz` skips DB/object-storage checks when clients are not configured.
6. Python owns lease/heartbeat/retry/cancel/finalize behavior, conflicting with the target rule that Go owns business Job scheduling and lifecycle.
7. Checkpoint persistence needs an explicit Agent Session identity and fencing contract.
8. Legacy novel/content graphs are deterministic workflow graphs, not the target general-purpose Deep Agent harness.

## Reuse candidates

- Go module composition, HTTP/API and repository patterns (after auth/tenant review).
- Outbox/Inbox, RocketMQ integration, idempotency and event projection concepts.
- Lease/heartbeat/fencing semantics as Go-owned behavior and conformance tests.
- Prompt versioning, canonical hashes, JSON Schema validation and frozen versions.
- Provider capability validation, immutable execution snapshots, artifact SHA-256 and S3 key scoping.
- LangGraph checkpoint adapter concepts, after redesigning identity and ownership.

## Redesign / retire

- Retire Python DurableWorker as platform scheduler.
- Rebuild Python Agent Engine as Deep Agents + LangGraph runtime only.
- Rebuild novel memory and project knowledge through provenance-aware Go Memory/Retrieval APIs.
- Do not migrate old SQL migration chain as the new schema baseline.
- Rebuild CI, Dockerfiles, Compose and deployment checks.
- Treat old media/video workflows as deferred modality adapters, not Creative Core.

## Decision

M0.2 repository-level architecture audit, API/schema mapping and static security/license review are complete. Local execution validation, clean-checkout build certification, automated security/dependency scans and source-license confirmation remain explicit gates before code migration. See the [detailed API/schema mapping](m0.2-detailed-contract-mapping.md), [security/license review](m0.2-security-license-review.md) and [audit report](m0.2-audit-report.md).
