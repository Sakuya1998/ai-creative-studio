# Product and Engineering Roadmap

## M0 — Architecture Foundation

Deliver RFC, diagrams, ownership boundaries, domain model, logical schema, message/runtime contracts, ADRs, standards, and verified legacy migration plan.

Exit: major ownership/lifecycle ambiguities resolved; contracts reviewable; open questions tracked.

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