# Database Schema Overview

Logical proposal only; validate names/types during implementation.

## Go-owned schemas

- identity: users, tenants, memberships, roles, permissions, api_keys.
- workspace: workspaces, workspace_members, workspace_objects, assets, upload_sessions.
- creative: projects, briefs, source_works, source_segments, derived_works, creative_teams, team_assignments.
- capability: roles, skills, skill_versions, agent_definitions, agent_versions, agent_assignments, tool_definitions, tool_versions.
- workflow: workflow_definitions, workflow_versions, workflow_runs, work_items, job_records, job_attempts, approvals.
- artifact: artifacts, artifact_versions, artifact_segments, artifact_assets, feedback, reviews, generation_attempts.
- adaptation: story_bibles, story_elements, adaptation_projects, adaptation_policies, adaptation_mappings, episodes, scenes.
- provider: provider_accounts, model_routes, provider_tasks, provider_callbacks, usage_records, pricing_snapshots.
- memory: memories, memory_embeddings, memory_links, memory_events.
- messaging: outbox_events, inbox_messages, inbox_conflicts, idempotency_records.
- audit: audit_events.

## Python-owned schema

agent_runtime: agent_sessions, graph checkpoints, and runtime metadata if needed. Let selected LangGraph checkpointer manage its table layout. Go business logic must not depend on checkpoint internals.

## Messaging persistence boundary

The logical Inbox key is `(tenant_id, consumer_name, message_id)`; the logical Outbox identity is the stable `message_id`. Both persist canonical envelope hashes. Inbox, business projection and any resulting Outbox record commit atomically in Go's transaction. See [M0.3.7 Inbox/Outbox Persistence Contract](../contracts/m0.3.7-inbox-outbox-persistence.md) for fields, retry semantics, ordering, claims and replay rules. This section is a logical schema contract, not executable DDL.

## Conventions

Use UUID or another globally unique opaque ID consistently. Include tenant_id on tenant-owned rows and enforce tenant filters. Use UTC timestamps. Prefer relational columns for invariants; JSONB only for versioned, validated payloads. Add unique constraints for artifact version number, capability keys, idempotency keys, and provider task IDs.

## Vector data

Embedding rows include provider/model identity, dimension, normalization, content hash, and index version. Use separate collections/tables or partitions for differing dimensions. Never hard-code one embedding dimension.

## Before production

Define retention/deletion, FK boundaries, backup/restore, tenant isolation tests, and migration rollback.
