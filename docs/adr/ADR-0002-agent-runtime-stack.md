# ADR-0002: Deep Agents, LangGraph, and LangChain

- Status: Proposed
- Date: 2026-12-21

## Context

Platform needs planning, subagents, reusable tools, stateful execution, checkpoints, and broad model integrations.

## Decision

Deep Agents is the higher-level Agent harness; LangGraph is stateful graph runtime; LangChain integrations provide models/messages/prompts/tools. They are complementary layers.

## Consequences

Pin compatible versions and test exact Python version, checkpointer, and provider integrations before M3. Deep Agents does not replace Go scheduler or business Workflow Engine.