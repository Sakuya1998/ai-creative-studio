# ADR-0009: Scoped Memory Layers

- Status: Proposed
- Date: 2026-12-21

## Decision

Separate graph working state, LangGraph checkpoint, project/user durable memory, episodic history, and source knowledge. Go governs durable memory; Python uses scoped APIs and owns graph checkpoints.

## Consequences

Transient feedback is not silently promoted to long-term memory. Embeddings are versioned by provider/model/dimension/index metadata.