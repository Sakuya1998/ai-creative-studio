# Product and Engineering Roadmap

## M0 — Architecture Foundation

### M0.1 — Product and architecture baseline

Deliver product scope, system architecture, domain model, logical schema, architecture diagrams and initial ADRs.

### M0.2 — Legacy repository audit

Pin the legacy source SHA, inventory Go/Python/SQL/deployment assets, identify defects and ownership conflicts, and produce a component-level migration matrix.

Status: source-tree audit documented. Local test/build, API/schema mapping and security/license validation remain pre-migration gates. See [M0.2 audit report](../migration/m0.2-audit-report.md).

### M0.3 — Contract freeze

Freeze Agent Execution, Agent Session/Checkpoint, Workflow/Job, Tool/Workspace/Memory and cross-service versioning contracts.

Status: normative v1 design documents, initial common-envelope/Agent Execution JSON Schemas and valid fixtures committed. Remaining: per-event schemas/invalid fixtures, strict resolved-manifest validation, Tool/Workspace/Memory OpenAPI, Go/Python validators and executable compatibility/integration tests. See [M0.3 contract freeze](../contracts/m0.3-contract-freeze.md).

### M0 exit criteria

Major ownership/lifecycle ambiguities resolved; contracts reviewable and versioned; migration risks and open validation gates tracked. M0 does not imply production code is implemented.

## M1 — Platform Foundation

Go service skeleton, configuration, health/readiness, PostgreSQL migrations, identity/tenant foundation, RocketMQ Outbox/Inbox, object storage integration, structured logging/tracing, CI, local Compose.

Exit: clean checkout builds; integration tests prove DB/message/object-store paths; secrets and tenant isolation tested.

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
