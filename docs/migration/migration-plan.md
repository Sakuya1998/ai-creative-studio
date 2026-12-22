# Legacy Migration Plan

## Principles

- New repository is architecture and development baseline.
- Legacy repository remains a read-only reference during migration.
- No blind wholesale copy and no long-term dual ownership of one module.
- Migrate only code passing tests, security/dependency review, and boundary review.
- Go owns business state, scheduling, provider task lifecycle and business data.
- Python owns Agent execution internals and LangGraph checkpoint persistence only.

## Phases

### M0.2 — Repository audit (completed with execution gates outstanding)

Source pinned at `ai-content-platform@8689bf262d59c743753af14175e40df5623dc258`.
See [M0.2 Audit Report](m0.2-audit-report.md).

Completed: source tree inventory, ownership conflict review, blocker identification and component migration decisions.

Completed: detailed Go/API/SQL/event mapping, static security/license review and owner authorization to reuse code/tests/prompts/migrations. Outstanding before selecting components for migration: pinned legacy Go/Python test execution, clean-checkout CI/build validation, automated dependency/license/vulnerability/secret scans, and third-party notice review. See [reuse authorization](legacy-reuse-authorization.md), [detailed mapping](m0.2-detailed-contract-mapping.md) and [security/license review](m0.2-security-license-review.md).

### M0.3 — Contract freeze

1. Freeze AgentExecution command/result/event schemas.
2. Define Agent Session identity and checkpoint fencing metadata.
3. Define Go-owned Job/Workflow state machine and Outbox/Inbox semantics.
4. Define Tool invocation, Workspace access and Memory/Retrieval APIs.
5. Add compatibility and conformance tests before implementing adapters.

### M0.4 — Platform foundation

1. Implement Go-owned Job/Workflow lifecycle, lease, heartbeat, fencing, retry, cancel and timeout.
2. Implement transactional Outbox/Inbox and RocketMQ relay/projection.
3. Implement Artifact/Version/Asset metadata and immutable execution snapshots.
4. Establish Go-owned migrations and schema permissions.

### M0.5 — Agent Engine foundation

1. Create Python package and runtime image from a clean baseline.
2. Add Deep Agents harness + LangGraph runtime.
3. Add thin command consumer and result/event publisher.
4. Add checkpoint saver scoped by Agent Session and fencing token.
5. Ensure Python cannot mutate Go business tables or schedule Jobs.

### M1+ — Creative Core and first vertical slice

Implement generic Creative Project / Brief / Team / Role / Skill / Agent / Workflow / Artifact / Feedback first. Then deliver novel-to-screenplay with source provenance and Story Bible retrieval. Add image/video/audio modalities only after this slice is stable.

## Component migration matrix

| Legacy area | Target | Decision |
|---|---|---|
| Go API / modular composition | Go Platform | Selective reuse after auth and tenant review |
| Identity / authorization | Go Platform | Refactor and security-test |
| Job scheduler / task lifecycle | Go Workflow Engine | Move ownership to Go; reuse semantics, rewrite |
| Outbox / Inbox / RocketMQ | Go Messaging | Reuse patterns after delivery/ordering tests |
| Python DurableWorker | None | Retire; do not port scheduler |
| Python Agent runtime | Python Agent Engine | Rebuild around Deep Agents + LangGraph |
| LangGraph checkpoint saver | Python Agent Engine | Refactor for Agent Session and fencing |
| Novel/content graphs | Agent workflows | Reference only; rebuild against generic Creative domain |
| Prompt governance | Go Governance | Selective reuse and contract alignment |
| Provider governance / usage | Go Provider Governance | Go owns task lifecycle, quota and cost records |
| Memory | Go Memory + Retrieval, Python adapter | Redesign scopes, provenance and embedding metadata |
| Workspace / artifact access | Go Workspace API + object storage | Go controls authorization; Python gets restricted backend |
| Media/video pipeline | Capability/provider adapters | Defer until text vertical slice |
| Legacy SQL migration chain | None as target baseline | Create clean Go-owned migrations |
| CI/CD, Docker, Compose, scripts | Root tooling | Rebuild and verify from clean checkout |

## Non-negotiable boundaries

- No Python writes to Go business tables.
- No Python Job scheduler, lease authority, retry authority or ProviderTask source of truth.
- No duplicate business state machine between Go and Python.
- Agent checkpoint is not Artifact, user Memory or business workflow state.
- Every cross-service command/event is versioned, idempotent and traceable.
- Workspace access is scoped and authorized by Go.
- Provider secrets are never exposed to arbitrary Agent tools.

## Exit criteria

Every migrated module has an owner, tests, dependency inventory, security/license review and rollback plan. No duplicate scheduler/provider task source of truth. Contracts are versioned and tested. A clean checkout builds. Production cutover and rollback are documented.
