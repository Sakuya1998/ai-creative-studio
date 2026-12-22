# Product and Engineering Roadmap

## M0 — Architecture Foundation

### M0.1 — Product and architecture baseline

Deliver product scope, system architecture, domain model, logical schema, architecture diagrams and initial ADRs.

Status: baseline documented. ADRs 0001–0003 and 0005–0012 are accepted; ADR-0004 is explicitly deferred with an M1 PoC owner and evidence gate.

### M0.2 — Legacy repository audit

Pin the legacy source SHA, inventory Go/Python/SQL/deployment assets, identify defects and ownership conflicts, and produce a component-level migration matrix.

Status: source-tree, API/SQL mapping and static security/license reviews documented. Legacy execution validation, automated scans and rights confirmation remain external blockers before any code reuse. See [M0.2 audit report](../migration/m0.2-audit-report.md), [detailed mapping](../migration/m0.2-detailed-contract-mapping.md) and [security/license review](../migration/m0.2-security-license-review.md).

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

Architecture and contract deliverables are complete. Formal M0 exit remains blocked by legacy execution validation and source-code reuse authorization/security gates. See [M0 Acceptance Report](m0-acceptance-report.md).

## M1 — Platform Foundation

Go service skeleton, configuration, health/readiness, PostgreSQL migrations, identity/tenant foundation, RocketMQ Outbox/Inbox, object storage integration, structured logging/tracing, CI, local Compose.

Exit: clean checkout builds; integration tests prove DB/message/object-store paths; secrets and tenant isolation tested. RocketMQ implementation is gated by ADR-0004 PoC evidence.

## M2 — Creative Core

Workspace, Project, Brief, Role, Skill, Agent Definition/version, Team/Assignment, Artifact/Version, Asset, Feedback, Review, Generation Attempt.

Exit: tests cover CRUD, version pinning, ACL, immutable history, feedback lineage.

## M3 — Agent Engine

Python package/runtime, Deep Agents harness, LangGraph execution, checkpointer, Skill loader, Agent factory, Tool/Memory/Workspace adapters, command/event transport.

Exit: Agent can execute, checkpoint, interrupt, resume, emit validated result, reject stale fencing token.

## M4 — Workflow Engine

Workflow definitions/versions, Runs, Work Items, scheduler, leases, heartbeat, retry/cancel/deadline, human review gates.

Exit: durable workflow survives restart and duplicate delivery without duplicate accepted results.

## M5 — Novel-to-Screenplay

Source ingestion, segmentation, Story Bible, adaptation brief/policy, episode/scene breakdown, screenplay generation, provenance, review, targeted regeneration.

Exit: user traces scene to source and revises from feedback without overwriting prior versions.

## M6 — Multimodal expansion

Image, audio, music, video, storyboard, voice, cross-media pipelines through governed capabilities and Provider Tasks.

Exit: each modality has typed artifact schema, asset lifecycle, task reconciliation, usage accounting, safety review.

## Prioritization

Do not start multimodal integrations before Artifact, Asset, Provider Task, Feedback, and Workflow lifecycle are stable. Do not build visual workflow designer before a production workflow proves primitives.
