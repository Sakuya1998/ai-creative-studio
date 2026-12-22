# Architecture Decision Records

ADRs record context, alternatives, decisions, consequences and status. The accepted M0 baseline includes ADRs 0001–0003 and 0005–0012. M1 can start from that baseline. ADR-0004 remains deferred pending the M1 RocketMQ client/server PoC, which gates broker implementation. See the [M0 Acceptance Report](../development/m0-acceptance-report.md) and [roadmap](../development/roadmap.md).

| ADR | Decision | Status |
|---|---|---|
| 0001 | Go Control Plane + Python Agent Engine | **Accepted** |
| 0002 | Deep Agents, LangGraph, LangChain layering | **Accepted** |
| 0003 | Business Workflow vs Agent Graph | **Accepted — M0.3 boundary** |
| [0004](ADR-0004-rocketmq.md) | RocketMQ asynchronous messaging | **Deferred — M1 broker implementation gate** |
| 0005 | PostgreSQL schema/role ownership | **Accepted — M0 architecture** |
| 0006 | S3-compatible object storage abstraction | **Accepted** (vendor selection in M1) |
| 0007 | Role / Skill / Agent / Tool separation | **Accepted** |
| 0008 | Typed Artifact and immutable versions | **Accepted** |
| 0009 | Scoped Memory architecture | **Accepted** |
| 0010 | Provider governance and task lifecycle | **Accepted** |
| 0011 | Feedback and Generation Attempt lineage | **Accepted** |
| 0012 | Source/Derived Work provenance | **Accepted** |
| [0013](ADR-0013-go-control-plane-http-and-configuration.md) | Go Control Plane HTTP routing and configuration | **Accepted ? M1** |

M0.3 normative contracts:
- Agent Execution v1
- Agent Session and Checkpoint v1
- Workflow and Job v1
- Tool, Workspace and Memory v1
- Cross-Service Contract Versioning
- RocketMQ logical routing, retry and replay semantics (vendor-specific behavior remains gated by ADR-0004)

M0.3 includes executable schemas and compatibility fixtures validated by target CI. Service integration and vendor-specific behavior require validation during implementation. See the [M0.3 Contract Freeze](../contracts/m0.3-contract-freeze.md) and [target contract CI](https://github.com/Sakuya1998/ai-creative-studio/actions/runs/50961045950).
