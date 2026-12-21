# ADR-0005: PostgreSQL with Schema and Role Isolation

- Status: Proposed
- Date: 2026-12-21

## Decision

Use PostgreSQL for transactional platform data. Go owns business schemas/migrations. Python owns only Agent checkpoint schema through a separate DB role. Prefer APIs over cross-owner SQL.

## Consequences

Shared cluster is acceptable initially, but grants must enforce ownership. Backup/retention and migrations are independently managed. Checkpoint internals are not business API.