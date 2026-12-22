# Product and Engineering Roadmap

## M0 — Architecture Foundation

### M0.1 — Product and architecture baseline

Deliver product scope, system architecture, domain model, logical schema, architecture diagrams and initial ADRs.

Status: architecture baseline is documented. ADR-0003 and ADR-0005 are accepted; ADR-0004 is explicitly deferred with an M1 PoC owner and evidence gate. Remaining ADRs retain Proposed status until their options and evidence are complete.

### M0.2 — Legacy repository audit

Pin the legacy source SHA, inventory Go/Python/SQL/deployment assets, identify defects and ownership conflicts, and produce a component-level migration matrix.

Status: source-tree audit documented. Local test/build, detailed API/schema mapping, and security/license validation remain pre-migration gates. See [M0.2 audit report](../migration/m0.2-audit-report.md).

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
- M0.3.11 Go checksums, exact-version Python dependency inputs and pinned CI toolchains.

Remaining M0.3 work:
- Hosted clean-checkout CI must pass all validation, Go/Python tests and drift checks.
- Python package artifact hashes / hash-enforced installation remain supply-chain hardening.
- Database-backed concurrency tests and RocketMQ compatibility PoC are explicit M1 prerequisites, not M0 claims.

### M0 exit criteria

- Architecture/domain/data ownership and Go/Python boundaries are unambiguous.
- All normative v1 contracts have executable schemas/fixtures and compatibility checks appropriate to their boundary.
- ADRs required by M0 are accepted or explicitly deferred with rationale and owner.
- M0.2 audit conclusions, detailed migration mapping, and security/license/build validation gates are closed or explicitly accepted as external blockers before code migration.
- Clean-checkout validation is reproducible and the final M0 acceptance report distinguishes passed, blocked and deferred evidence.
- M0 does not imply production services or runtime infrastructure are implemented.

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
