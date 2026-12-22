# ADR-0003: Business Workflow and Agent Graph Boundary

- Status: **Accepted**
- Date: 2026-12-21
- Decision scope: M0.3 contract baseline

## Context

The platform needs durable business workflows, scheduler-controlled execution and stateful Agent graphs. The legacy implementation mixed Python worker/job lifecycle concerns with LangGraph execution. This creates competing authorities for retry, cancellation, lease and business state.

## Decision

Go owns Workflow Definition, Workflow Run, Work Item, Job, lease, heartbeat, fencing, retry, cancellation, timeout, provider task lifecycle and business transitions.

Python owns the Agent Harness, LangGraph StateGraph execution, internal planning/subagents, interrupt/resume mechanics and Agent checkpoint payloads.

Cross-boundary communication uses versioned commands and events plus authenticated Go APIs for Tool, Workspace and Memory capabilities. RocketMQ remains the preferred transport pending the M1 PoC under [ADR-0004](ADR-0004-rocketmq.md). See the [M0.3 contract freeze](../contracts/m0.3-contract-freeze.md) for schemas and conformance evidence.

## Consequences

- Graph node names and internal graph state are not public business contracts.
- Agent Session identity is stable and distinct from Job and Execution IDs.
- Technical retries preserve logical execution/session identity but acquire a new Go lease/fencing token.
- Creative regeneration creates a new Generation Attempt and normally a new Agent Session.
- Python cannot write Go-owned business tables or acquire/renew Job leases.
- Interrupts map to Go-owned InputRequest/Review business records.
- A proposed Artifact is not a business Artifact until Go validates and persists it.
- Contract changes require compatibility tests and versioned rollout.

## Verification

Both Go and Python CI must validate shared JSON fixtures. Integration tests must cover duplicate delivery, stale fencing, resume, cancellation, idempotency and cross-tenant authorization.
