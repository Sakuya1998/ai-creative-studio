# ADR-0001: Go Control Plane and Python Agent Engine

- Status: Proposed
- Date: 2026-12-21

## Context

The product needs durable business APIs, multi-tenant governance, job scheduling, and flexible Agent reasoning. Combining concerns in one runtime couples business lifecycle to framework internals.

## Decision

Go is Platform Control Plane and owner of business state/scheduling. Python is Agent Engine and owner of graph execution/checkpoints.

## Alternatives

All-Go simplifies deployment but weakens alignment with Python Agent ecosystem. All-Python simplifies Agent integration but risks coupling scheduler and runtime. Arbitrary microservices add premature operational complexity.

## Consequences

Requires explicit API/event contracts and two runtimes, while allowing independent evolution.