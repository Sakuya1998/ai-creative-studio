# ADR-0003: Business Workflow and Agent Graph Boundary

- Status: Proposed
- Date: 2026-12-21

## Decision

Go owns Workflow Definition, Workflow Run, Work Item, Job, lease, retry, cancellation, timeout, and business transitions. Python owns internal Agent Graph and checkpoint lifecycle.

## Consequences

Graph node names/internal state are not public business contracts. Interrupts translate into business input/review states. Scheduler retry and creative regeneration are distinct.