# ADR-0005: PostgreSQL with Schema and Role Isolation

- Status: **Accepted — M0 architecture and ownership decision**
- Date: 2026-12-21
- Decision updated: 2026-12-22

## Context

The platform requires transactional consistency for tenant-scoped business records, workflow/job state, event Inbox/Outbox, artifact metadata, audit and durable memory. The Python Agent Engine requires persistence for LangGraph checkpoints, but must not become a second owner of business state or migrations.

The platform is initially operated by a small team. A single PostgreSQL cluster reduces operational complexity, provided database roles and schemas enforce the service boundary rather than relying on convention.

## Options considered

1. **PostgreSQL with schema and role isolation** — shared cluster, separate Go-owned business schemas and Python-owned checkpoint schema, distinct migration/runtime credentials.
2. **Separate PostgreSQL clusters from day one** — stronger infrastructure isolation, but adds deployment, backup, monitoring and connection-management overhead before workload scale and independent RPO/RTO requirements are known.
3. **Shared schema and shared credentials** — simplest initially, but cannot enforce ownership and allows accidental cross-service writes.

## Decision

Use PostgreSQL as the transactional relational database. Initially it may be one cluster, with strict ownership:

- Go owns and migrates all business schemas, including identity, workspace, creative, capability, workflow, artifact, adaptation, provider, memory, messaging and audit.
- Python owns only its Agent runtime/checkpoint schema and uses a separate database role with no write privileges on Go business schemas.
- Go runtime, Go migration, Python runtime and Python checkpoint migration credentials are distinct roles where operationally practical. Migration credentials are never embedded in runtime images.
- Cross-owner reads/writes use authenticated Go APIs or explicitly approved read-only interfaces; Python does not connect directly to Go business tables.
- Object storage remains the owner of bytes, not metadata or authorization. RocketMQ remains transport, not the system of record.

A shared cluster is an initial deployment choice, not a permanent requirement. Split clusters when measured isolation, scaling, residency, security or independent recovery requirements justify it.

## Consequences

**Positive**
- Transactional business updates and Outbox/Inbox can share one PostgreSQL transaction.
- One initial database platform reduces operational burden.
- Schema grants provide an enforceable boundary between Go and Python.
- Checkpoint storage can evolve independently from business schema.

**Trade-offs and controls**
- Cluster-level failure domain is shared initially; define backup/restore and RPO/RTO before production.
- Separate schemas alone are insufficient: revoke broad `PUBLIC` privileges and test actual role grants.
- Go business migrations and Python checkpoint migrations must be independently versioned and executed.
- Cross-service workflows remain asynchronous; no distributed SQL transaction is introduced.
- Production acceptance requires tenant isolation tests, role-permission tests, migration rollback tests and restore exercises.

## Revisit triggers

Revisit separate-cluster deployment when independent RPO/RTO, regulatory/data-residency boundaries, noisy-neighbor load, security isolation or operational scaling evidence requires it.
