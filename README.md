# AI Creative Studio

An extensible AI creative platform for multi-agent collaboration, multimodal content creation, and cross-media adaptation.

**Architecture baseline:** Go control plane + Python Agent Engine (Deep Agents / LangGraph / LangChain).

> **M0 Architecture Foundation was accepted on 2026-12-22.** M1 can start from the clean target baseline. Legacy reuse requires component-level validation under the migration plan. See the [M0 Acceptance Report](docs/development/m0-acceptance-report.md) and [Legacy Migration Plan](docs/migration/migration-plan.md).

## Product scope

AI Creative Studio supports creative work across novels, screenplays, film and short-form video, advertising, music, audio drama, comics, animation, and game narratives. It also supports adaptation between media, such as novel-to-series, novel-to-film, novel-to-audio-drama, and screenplay-to-video.

The platform models professional identities (Roles), reusable methods (Skills), executable agents (Agents), and external operations (Tools) as separate concepts. Creative workflows assemble these capabilities rather than hard-coding one runtime per profession.

## Architecture at a glance

- **Go Platform / Control Plane:** identity, tenancy, permissions, creative domain, workflow lifecycle, job scheduling, provider governance, memory and workspace APIs, artifact metadata, audit, quotas, and messaging.
- **Python Agent Engine:** Deep Agents harness, LangGraph execution, planning, subagents, skill loading, model/tool adapters, streaming, and graph checkpoints.
- **PostgreSQL:** business data owned by Go; Agent Engine checkpoints isolated by schema/database role.
- **Messaging:** asynchronous commands and events between the platform and Agent Engine. RocketMQ is the preferred transport pending the M1 compatibility PoC.
- **S3-compatible object storage (RustFS or managed S3):** durable assets and workspace objects; Go owns metadata and authorization.
- **Web application:** creative workspace, project/team configuration, artifact review, feedback, and generation controls.

Go owns business execution lifecycle. Python owns the internal execution of an Agent graph. These are intentionally separate control planes.

## Repository layout

```text
apps/
  control/                 Go Control Plane HTTP skeleton and contract assets
  agent-engine/             Python contract assets (Agent Engine runtime planned)
  web/                      Web application (planned)
packages/
  contracts/                Versioned API and event contracts
  schemas/                  JSON Schemas and structured output schemas
  sdk/                      Generated/client SDKs (later)
  prompts/                  Governed prompt assets
capabilities/               Reusable modality/provider capabilities
skills/                     Profession- and task-oriented skills
workflows/                  Creative workflow definitions
infra/                       Local development and deployment assets
tools/                       Code generation and validation
docs/
  architecture/              System architecture and boundaries
  domain/                    Creative domain model
  database/                  Data ownership and schema design
  contracts/                 Messaging and runtime contracts
  migration/                 Legacy assessment and migration plan
  development/               Engineering standards and roadmap
  adr/                       Architecture Decision Records
```

Directories will be introduced when they contain owned code or documentation; this tree is a target layout, not a mandate to create empty directories.

## Planned text creation scenarios

M5 starts with original novels, screenplays, articles and columns, and brand copy. A creator selects a template and starts with a brief. Later M5 scenarios cover narrative nonfiction, teaching materials, speeches and spoken scripts, poetry and lyrics, and interactive narratives. Each scenario has its own deliverable, review criteria and revision targets.

Novel-to-screenplay adaptation is a separate end-to-end scenario. It starts from a selected source work and validates segmentation, adaptation policy, Story Bible retrieval, scene-level source mapping and targeted revision. All text scenarios share the workspace, workflow execution, review and artifact history.

M6 adds independent comics, audio programs, music and screen production using shared image, audio and video capabilities. See the [text creation scenarios](docs/domain/text-creation-scenarios.md) for the planned M5 scope and acceptance criteria.

## Architecture documents

- [Architecture RFC](docs/architecture/architecture-rfc.md)
- [System overview](docs/architecture/system-overview.md)
- [Architecture diagrams](docs/architecture/diagrams.md)
- [Go / Python boundary](docs/architecture/go-python-boundary.md)
- [Agent Engine design](docs/architecture/agent-engine-design.md)
- [Workflow Engine design](docs/architecture/workflow-engine-design.md)
- [Memory architecture](docs/architecture/memory-architecture.md)
- [Workspace architecture](docs/architecture/workspace-architecture.md)
- [Creative domain model](docs/domain/creative-domain-model.md)
- [Artifact model](docs/domain/artifact-model.md)
- [Capability model](docs/domain/capability-model.md)
- [Adaptation domain](docs/domain/adaptation-domain.md)
- [Database overview](docs/database/schema-overview.md)
- [Data ownership](docs/database/data-ownership.md)
- [Contract index](docs/contracts/README.md)
- [M0.3 Contract Freeze](docs/contracts/m0.3-contract-freeze.md)
- [M0.2 Audit Report](docs/migration/m0.2-audit-report.md)
- [M0.2 Detailed API / SQL Mapping](docs/migration/m0.2-detailed-contract-mapping.md)
- [M0.2 Security and License Review](docs/migration/m0.2-security-license-review.md)
- [Legacy Reuse Authorization](docs/migration/legacy-reuse-authorization.md)
- [M0 Acceptance Report](docs/development/m0-acceptance-report.md)
- [Legacy assessment](docs/migration/legacy-assessment.md)
- [Migration plan](docs/migration/migration-plan.md)
- [Development standards](docs/development/engineering-standards.md)
- [Roadmap](docs/development/roadmap.md)
- [ADR index](docs/adr/README.md)

## Development status

| Milestone | Scope | Status |
|---|---|---|
| M0 | Architecture baseline, legacy audit and contract freeze | [Accepted](docs/development/m0-acceptance-report.md) |
| M1 | Platform foundation | In progress. The [Go Control Plane HTTP skeleton](apps/control/README.md) is available. RocketMQ implementation requires the [ADR-0004 PoC](docs/adr/ADR-0004-rocketmq.md). |
| M2 | Creative core | Not started |
| M3 | Agent Engine | Not started |
| M4 | Workflow Engine | Not started |
| M5 | Text creation and adaptation | Planned |
| M6 | Multimodal expansion | Not started |

## Core principles

1. Role, Skill, Agent, and Tool are distinct domain concepts.
2. Go owns business state and scheduling; Python owns graph execution and checkpoints.
3. The platform uses versioned contracts and idempotent asynchronous processing.
4. Artifacts are immutable/versioned outputs; feedback creates explicit new attempts.
5. Source provenance is preserved during adaptation and transformation.
6. Memory is scoped; transient feedback is not silently promoted to long-term preference.
7. Provider credentials, budgets, permissions, and usage are centrally governed.
8. External tool execution is mediated by authenticated, least-privilege interfaces.

## License

No license has been selected yet. Until a license is added, all rights are reserved by the repository owner.
