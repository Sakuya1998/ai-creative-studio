# ADR-0002: Deep Agents, LangGraph, and LangChain

- Status: Accepted
- Date: 2026-12-21

## Context

Platform needs planning, subagents, reusable tools, stateful execution, checkpoints, and broad model integrations.

## Decision

Deep Agents is the higher-level Agent harness; LangGraph is stateful graph runtime; LangChain integrations provide models/messages/prompts/tools. They are complementary layers.

## Decision boundary

Exact framework/provider versions, checkpoint backend compatibility and supported Python patch versions remain an M3 implementation gate. This ADR accepts the layering, not a claim that a production runtime has already been validated.

## Consequences

Pin compatible versions and test exact Python version, checkpointer, and provider integrations before M3. Deep Agents does not replace Go scheduler or business Workflow Engine.