# Architecture Decision Records

ADRs record context, alternatives, decision, consequences, and status. Accepted decisions may be revisited when evidence invalidates assumptions. ADR-0004 is explicitly deferred until the RocketMQ client/server PoC passes.

| ADR | Decision | Status |
|---|---|---|
| 0001 | Go Control Plane + Python Agent Engine | **Accepted** |
| 0002 | Deep Agents, LangGraph, LangChain layering | **Accepted** |
| 0003 | Business Workflow vs Agent Graph | **Accepted — M0.3 boundary** |
| 0004 | RocketMQ asynchronous messaging | **Deferred — M1 client/topology PoC required** |
| 0005 | PostgreSQL schema/role ownership | **Accepted — M0 architecture** |
| 0006 | S3-compatible object storage abstraction | **Accepted** (vendor selection in M1) |
| 0007 | Role / Skill / Agent / Tool separation | **Accepted** |
| 0008 | Typed Artifact and immutable versions | **Accepted** |
| 0009 | Scoped Memory architecture | **Accepted** |
| 0010 | Provider governance and task lifecycle | **Accepted** |
| 0011 | Feedback and Generation Attempt lineage | **Accepted** |
| 0012 | Source/Derived Work provenance | **Accepted** |

M0.3 normative contracts:
- Agent Execution v1
- Agent Session and Checkpoint v1
- Workflow and Job v1
- Tool, Workspace and Memory v1
- Cross-Service Contract Versioning
- RocketMQ logical routing, retry and replay semantics (vendor-specific behavior remains gated by ADR-0004)

Contract documentation establishes a baseline. Executable schemas, compatibility fixtures and integration tests remain required before production rollout.
