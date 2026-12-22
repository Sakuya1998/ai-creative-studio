# Legacy Migration Plan

M0 was accepted on 2026-12-22. M1 can start from the clean target baseline. Each legacy component is eligible for reuse only after it passes the gates below. See the [M0 Acceptance Report](../development/m0-acceptance-report.md) and [roadmap](../development/roadmap.md).

## Principles

- The target repository is the architecture and development baseline.
- Legacy repository remains a read-only reference during migration.
- No blind wholesale copy and no long-term dual ownership of one module.
- Go owns business state, scheduling, provider task lifecycle and business data.
- Python owns Agent execution internals and LangGraph checkpoint persistence only.

## Phases

### M0.2 — Legacy repository audit (Complete)

The audit covered the source tree, API and SQL mapping, ownership conflicts, owner authorization and hosted checks against `ai-content-platform@8689bf262d59c743753af14175e40df5623dc258`. The pinned revision failed Go tests/vet, Python pytest collection and both image builds. Dependency advisories and third-party license review remain reuse gates. See the [M0.2 Audit Report](m0.2-audit-report.md), [detailed mapping](m0.2-detailed-contract-mapping.md), [security/license review](m0.2-security-license-review.md) and [pinned legacy validation run](https://github.com/Sakuya1998/ai-creative-studio/actions/runs/50961830070).

### M0.3 — Contract freeze (Complete)

Agent Execution, Agent Session and Checkpoint, Workflow and Job, Tool/Workspace/Memory, Inbox/Outbox and messaging semantics were frozen with executable conformance assets. See the [M0.3 Contract Freeze](../contracts/m0.3-contract-freeze.md) and [target contract CI](https://github.com/Sakuya1998/ai-creative-studio/actions/runs/50961045950).

### M1 — Platform Foundation

Establish the Go service, clean Go-owned PostgreSQL migrations and permissions, identity/tenancy, object storage, transactional Outbox/Inbox and local infrastructure. Gate the RocketMQ adapter on the M1 PoC and [ADR-0004](../adr/ADR-0004-rocketmq.md) acceptance.

### M2 — Creative Core

Implement Workspace, Project, Brief, Team, Role, Skill, Agent Definition and Assignment, Artifact and immutable Artifact Versions, Asset, Feedback, Review and Generation Attempt.

### M3 — Agent Engine

Build the Python package and runtime image on the target baseline. Add the Deep Agents harness, LangGraph execution, command/event adapters and checkpoint persistence scoped by Agent Session and fencing token.

### M4 — Workflow Engine

Implement Go-owned Workflow and Job lifecycle, leases, heartbeats, fencing, retry, cancellation, deadlines and human review gates.

### M5 — Text Creation and Adaptation

Build the shared workspace and versioned [text scenario templates](../domain/text-creation-scenarios.md) on the target Creative Core, Agent Engine and Workflow Engine. Validate independent creation from a brief. Validate adaptation with source provenance, Story Bible retrieval, adaptation policy, scene generation and targeted revision.

### M6 — Multimodal Expansion

Build independent comics, audio programs, music and short film workflows using governed image, audio, music and video capabilities. Start integrations once the required Workflow, Artifact, Asset, Feedback and Provider Task paths are stable.

## Component reuse gates

Proceed with direct reuse and refactoring of eligible owner-owned assets under the [reuse authorization](legacy-reuse-authorization.md).

For each candidate, record the pinned source revision and path, target path and owner, disposition, test evidence and rollback or replacement plan. Before porting it:

1. Validate target contracts, ownership boundaries and authorization. Build from a clean target checkout and run the applicable tests. Rebuild or replace components with unresolved build or test failures.
2. Review dependencies and security, including applicable vulnerability, secret and container checks. Use the [legacy Python dependency candidate](legacy-python-dependencies/README.md) for disposition and scan evidence. Remediate affected Python dependencies and re-audit the selected versions before reuse.
3. Verify licenses, notices and redistribution rights for any third-party material or dependencies included in the selected component or assets. Resolve inventory gaps that affect that component and record the evidence in the [Legacy Reuse License Record](legacy-reuse-license-record.md).

Create the target database schema with clean Go-owned migrations. Any legacy data migration requires a separate mapping, dry run, reconciliation and rollback plan.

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
| Media/video pipeline | Capability/provider adapters | Rebuild for governed multimodal workflows |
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
