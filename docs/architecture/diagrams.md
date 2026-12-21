# Architecture Diagrams

These diagrams describe the intended M0 architecture. They are logical views, not deployment manifests.

## System context

```mermaid
flowchart TB
  U[Creator / Reviewer] --> WEB[Web App]
  WEB --> API[Go Control API]
  API --> DOMAIN[Creative Domain]
  DOMAIN --> WF[Workflow Engine]
  WF --> SCHED[Go Job Scheduler]
  SCHED <--> MQ[(RocketMQ)]
  MQ <--> PY[Python Agent Engine]
  PY --> GRAPH[Deep Agents + LangGraph]
  GRAPH --> ADAPTERS[Model / Tool / Memory / Workspace Adapters]
  ADAPTERS --> GATEWAY[Go Governed APIs]
  GATEWAY --> PROVIDER[Provider Governance]
  DOMAIN --> PG[(PostgreSQL)]
  WF --> PG
  SCHED --> PG
  GATEWAY --> PG
  GRAPH --> CP[(Agent Checkpoint Schema)]
  GATEWAY --> OBJ[(S3 / RustFS)]
  WEB --> API
```

## Business execution sequence

```mermaid
sequenceDiagram
  participant C as Creator
  participant G as Go Platform
  participant Q as RocketMQ
  participant P as Python Agent Engine
  participant S as Object Storage
  C->>G: Create project / brief / run
  G->>G: Validate policy and create Work Item + Job
  G->>Q: Publish execution command (Outbox)
  Q->>P: Deliver command
  P->>G: Resolve scoped context and tool grants
  P->>P: Run Agent graph and checkpoint
  P->>Q: Emit progress / result event
  Q->>G: Deliver event
  G->>G: Validate lease + fencing token
  G->>S: Store/authorize artifact assets
  G->>G: Persist Artifact Version and state transition
  G-->>C: Notify result / review request
```

## Ownership boundaries

```mermaid
flowchart LR
  subgraph Go[Go Control Plane - Business Source of Truth]
    ID[Identity / Tenant / RBAC]
    CD[Creative Domain]
    WF[Workflow / Job Scheduler]
    PG[Business PostgreSQL Schemas]
    MEM[Durable Memory API]
    WS[Workspace / Asset Metadata]
    GOV[Provider / Tool Governance]
  end
  subgraph Py[Python Agent Engine - Execution Runtime]
    H[Deep Agents Harness]
    LG[LangGraph Runtime]
    CK[Agent Checkpoints]
    SK[Skills / Subagents]
  end
  MQ[(RocketMQ)]
  OBJ[(S3-compatible storage)]
  Go <--> MQ
  MQ <--> Py
  H --> LG
  LG --> CK
  LG --> SK
  WS --> OBJ
  Py -->|Authenticated scoped APIs| MEM
  Py -->|Authorized workspace operations| WS
  Py -->|Governed tool/provider calls| GOV
```

## Invariants

- Go owns business state and scheduling; Python owns Agent graph execution and checkpoints.
- A Workflow Run, Work Item, Job, Agent Session, and LangGraph checkpoint are distinct identities.
- Every state-changing runtime result is checked against the current lease and fencing token.
- RocketMQ delivery is at-least-once; consumers are idempotent.
- Object storage bytes are not authorization metadata.
- Artifact Versions are immutable; regeneration creates a new attempt/version.
```
