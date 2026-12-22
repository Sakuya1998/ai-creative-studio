# Product and Engineering Roadmap

## M0 — Architecture Foundation (Accepted)

### M0.1 — Product and architecture baseline

Deliver product scope, system architecture, domain model, logical schema, architecture diagrams and initial ADRs.

Status: baseline documented. ADRs 0001–0003 and 0005–0012 are accepted; ADR-0004 is explicitly deferred with an M1 PoC owner and evidence gate.

### M0.2 — Legacy repository audit

Pin the legacy source SHA, inventory Go/Python/SQL/deployment assets, identify defects and ownership conflicts, and produce a component-level migration matrix.

The audit is complete. It includes source and contract mapping, owner authorization and hosted validation of the pinned revision. Legacy Go/Python tests and image builds failed, and security and third-party license findings apply to the affected reuse candidates. See the [M0.2 audit report](../migration/m0.2-audit-report.md), [security/license review](../migration/m0.2-security-license-review.md) and [pinned legacy validation run](https://github.com/Sakuya1998/ai-creative-studio/actions/runs/50961830070).

### M0.3 — Contract freeze

Freeze Agent Execution, Agent Session/Checkpoint, Workflow/Job, Tool/Workspace/Memory and cross-service versioning contracts.

Completed increments:
- M0.3.1 Agent Execution event conformance assets.
- M0.3.2 closed-world execution command manifest.
- M0.3.3 shared Go/Python typed models and fixture validation.
- M0.3.4 Session/Checkpoint identity and fencing conformance.
- M0.3.5 typed event models and schema/model drift detection.
- M0.3.6 deterministic Go event-ingestion reducer and reliability semantics.
- M0.3.7 durable Inbox/Outbox persistence contract and PostgreSQL ownership ADR.
- M0.3.8 Tool/Workspace/Memory OpenAPI 3.1, scoped security context, error model and request-context fixtures.
- M0.3.9 RocketMQ logical topics, tags, consumer groups, message groups, retry/DLQ/replay semantics and ADR-0004 deferral.
- M0.3.10 shared Go/Python semantic scenarios for resume, cancellation, stale fencing, artifact proposal and duplicate delivery.
- M0.3.11 Go checksums, exact-version Python dependency inputs and pinned CI toolchains; target hosted CI passed.

### M0 acceptance

M0 was accepted on 2026-12-22. The accepted baseline includes architecture, the legacy audit and executable contracts validated by target CI. See the [M0 Acceptance Report](m0-acceptance-report.md) and [target contract CI](https://github.com/Sakuya1998/ai-creative-studio/actions/runs/50961045950).

## M1 — Platform Foundation

M1 can start from the clean target baseline. Any legacy component selected for reuse must pass the [per-component gates](../migration/migration-plan.md#component-reuse-gates).

Go service skeleton, configuration, health/readiness, Go-owned PostgreSQL migrations, identity/tenant foundation, transactional Outbox/Inbox, object storage integration, structured logging/tracing, CI, local Compose. The RocketMQ adapter requires acceptance of [ADR-0004](../adr/ADR-0004-rocketmq.md) after the compatibility PoC.

Exit criteria include a clean-checkout build, integration tests for DB/message/object-store paths, and tests for secret handling and tenant isolation.

## M2 — Creative Core

Workspace, Project, Brief, Role, Skill, Agent Definition/version, Team/Assignment, Artifact/Version, Asset, Feedback, Review, Generation Attempt.

Exit: tests cover CRUD, version pinning, ACL, immutable history, feedback lineage.

## M3 — Agent Engine

Python package/runtime, Deep Agents harness, LangGraph execution, checkpointer, Skill loader, Agent factory, Tool/Memory/Workspace adapters, command/event transport.

Exit: Agent can execute, checkpoint, interrupt, resume, emit validated result, reject stale fencing token.

## M4 — Workflow Engine

Workflow definitions/versions, Runs, Work Items, scheduler, leases, heartbeat, retry/cancel/deadline, human review gates.

Exit: durable workflow survives restart and duplicate delivery without duplicate accepted results.

## M5 — Text Creation and Adaptation

Deliver a shared workspace that starts a project from a selected text template. The first batch validates original novels, screenplays, articles and columns, and brand copy. The next batch extends the same workspace to narrative nonfiction, teaching materials, spoken scripts, poetry and lyrics, and interactive narratives. See the [scenario definitions and acceptance criteria](../domain/text-creation-scenarios.md).

Validate novel-to-screenplay adaptation as a separate flow. It covers source import, segmentation, Story Bible retrieval, adaptation policy, scene generation, provenance and targeted regeneration.

Each delivered text template has an end-to-end acceptance case covering a brief, a typed deliverable, review and a targeted revision that preserves prior versions. The adaptation case also traces a revised scene back to the selected source version and segment.

## M6 — Multimodal expansion

Deliver independent comics, audio programs, music and short films, plus a cross-media example. These scenarios share governed image, audio, music, video, storyboard and voice capabilities. Integrations depend on stable Workflow, Artifact and Asset lifecycle, Feedback, and Provider Task governance. Text template delivery and the adaptation flow each have their own acceptance criteria.

Each modality has a typed artifact schema, asset lifecycle, task reconciliation, usage accounting and safety review.

## Prioritization

Do not start multimodal integrations before Artifact, Asset, Provider Task, Feedback, and Workflow lifecycle are stable. Do not build visual workflow designer before a production workflow proves primitives.
