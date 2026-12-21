# Architecture RFC: AI Creative Studio

- Status: Proposed M0 baseline
- Date: 2026-12-21

## Context and goals

AI Creative Studio is a multi-domain creative platform, not a single video generator or a collection of profession-specific bots. It supports novels, screenplays, film, short video, advertising, music, audio, comics, animation, game narratives, and transformations between media.

Goals: model creative work independently of medium/provider; reuse Role, Skill, Agent, Tool; keep business lifecycle deterministic and auditable; support stateful Agent execution; preserve versions, provenance, feedback, and cost; expand modalities without redesigning the core.

Non-goals for M0: production APIs/UI, vendor lock-in, unrestricted autonomous tools, wholesale legacy migration.

## Decisions

1. Go is the Platform Control Plane and owner of business state.
2. Python is the Agent Engine and owner of graph execution/checkpoints.
3. Deep Agents is the Agent harness; LangGraph is the stateful graph runtime; LangChain supplies model/message/prompt/tool integrations.
4. Go owns Workflow Run and Job lifecycle. Python does not implement a second business scheduler.
5. PostgreSQL may be shared as infrastructure, but schemas and database roles are isolated by ownership.
6. RocketMQ transports versioned commands/events; delivery is at-least-once and consumers are idempotent.
7. S3-compatible storage holds bytes; Go owns Asset metadata and authorization.
8. Artifacts are typed and versioned. Published versions are immutable.
9. Feedback is explicit and linked to generation attempts and resulting versions.
10. Cross-media adaptation preserves source-to-derived mappings and provenance.

## Logical flow

Web calls Go APIs. Go validates identity, tenancy, permissions, quotas, and domain transitions. Go persists business state and publishes commands through an Outbox. Python consumes Agent commands, loads scoped context through platform interfaces, runs a LangGraph graph under Deep Agents, and reports progress/results. Go validates lease/fencing data and commits business transitions.

Long-running media generation is represented by Provider Tasks. Go owns task lifecycle, callback reconciliation, usage, and billing. Adapters may run in Go or constrained workers, but must not become a second scheduler.

## Domain

Core entities: Workspace, Creative Project, Brief, Team, Team Assignment, Role, Skill, Agent Definition/Version, Tool Definition, Workflow Definition/Version, Workflow Run, Work Item, Artifact, Artifact Version, Asset, Feedback, Review, Generation Attempt, Source Work, Derived Work, Source Mapping, and scoped Memory.

Support AUTO and MANUAL team modes. MVP may ship AUTO with user editing, while the model supports both.

## Reliability and governance

Use transactional Outbox and Inbox/idempotency. Jobs use leases, heartbeat, deadlines, retry counters, and fencing tokens. Stale workers cannot commit. Technical retry preserves logical idempotency where safe; creative regeneration creates a new Generation Attempt.

Trace project, workflow_run, work_item, job, agent_session, generation_attempt, provider_task, and artifact_version. Record pinned model/provider/prompt/skill versions, input snapshots, usage, cost, latency, and outcome. Redact secrets. Enforce tenant quotas and spend limits.

## Open decisions

Validate exact framework versions, checkpoint integration, RocketMQ client, provider gateway topology, tenancy isolation, retention, and licensing before production. Record final decisions in ADRs.