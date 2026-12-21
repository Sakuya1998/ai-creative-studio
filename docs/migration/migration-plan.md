# Legacy Migration Plan

## Principles

- New repository is architecture and development baseline.
- Legacy repository remains a reference during migration.
- No blind wholesale copy and no long-term dual ownership of one module.
- Migrate only code passing tests, security/dependency review, and boundary review.

## Sequence

1. Freeze and record legacy source commit SHA.
2. Inventory modules, APIs, DB tables/migrations, message schemas, deployment assets.
3. Classify each: migrate as-is, refactor then migrate, redesign, replace, retire.
4. Consolidate business scheduling/reliability in Go.
5. Keep Python limited to Agent execution and checkpoint ownership.
6. Reconcile schema ownership and create clean migrations.
7. Version API/event contracts and add compatibility tests.
8. Rebuild CI, Dockerfiles, local Compose, security scanning, readiness checks.
9. Migrate novel-to-screenplay vertical slice after Creative Core stabilizes.
10. Archive/mark legacy modules after cutover.

## Migration matrix

| Legacy area | Target | Decision |
|---|---|---|
| Go control API | apps/control | Selective migration |
| Identity/auth | Go platform | Reuse after security review |
| Job scheduler | Go workflow/execution | Consolidate in Go |
| RocketMQ reliability | Go messaging/execution | Reuse patterns, revalidate |
| Python Agent runtime | apps/agent-engine | Refactor |
| LangGraph graphs | Agent/workflow modules | Reassess per graph |
| Prompt governance | packages/prompts + Go registry | Reuse selectively |
| Memory | Go Memory Service + Python adapter | Redesign |
| Novel workflow | M5 adaptation workflow | Rebuild around generic domain |
| Video pipeline | modality capabilities/provider tasks | Defer |
| DB migrations | Go control migrations | Rebuild clean baseline |
| CI/CD/dev scripts | root tooling | Rebuild |

## Exit criteria

Every migrated module has owner, tests, dependency inventory, rollback. No Python writes Go business tables. No duplicate scheduler/provider task source of truth. Contracts are versioned/tested. Clean checkout builds. Production cutover and rollback are documented.