# Legacy Repository Reuse Authorization

Status: **Owner authorization confirmed**

Confirmation date: 2026-12-22  
Source repository: https://github.com/Sakuya1998/ai-content-platform  
Pinned source revision for M0.2 audit: `8689bf262d59c743753af14175e40df5623dc258`  
Destination repository: https://github.com/Sakuya1998/ai-creative-studio

## Authorization

The repository owner explicitly confirmed that:

1. The legacy `ai-content-platform` repository is owned by the same owner as `ai-creative-studio`.
2. The owner expressly authorizes reuse of legacy **source code, tests, prompts, schemas/contracts, SQL/migration assets and related engineering assets** in `ai-creative-studio`.
3. The authorization covers selective copying, adaptation, refactoring, rewriting and porting, subject to the target architecture, security review and migration plan.
4. This authorization does not require a wholesale repository copy. The target repository remains the architecture and product baseline.
5. The owner permits public redistribution of legacy assets they own and adaptations of those assets in source code, software packages, and container images.

In the project conversation on 2026-12-22, the owner directed the project to proceed with direct reuse and refactoring under this authorization.

## Scope and limitations

- The authorization covers assets owned by the repository owner.
- It does not override third-party dependency licenses, upstream notices, model/provider terms, fonts/media licenses or other third-party rights embedded in the legacy repository.
- The legacy Python project metadata declares `license = { text = "MIT" }`, but the pinned repository tree has no root `LICENSE`, `NOTICE` or `COPYING` file. Record provenance and any applicable third-party licenses for the selected assets. The repository-wide license text is a separate release decision.
- No secrets, credentials, customer data, production database contents or personal data are authorized for copying by this statement.
- No legacy SQL migration is automatically applied to the target database. Any data migration requires a separate table/column mapping, dry run, reconciliation and rollback plan.
- Security, dependency vulnerability, secret and container checks remain required. Owner authorization does not mean those checks have passed.

## Migration control

Every migrated component must record:
- Original repository and source path/revision.
- Target path and target owner.
- Decision: reuse, adapt, rewrite or retire.
- Tests and security checks performed.
- Third-party notices and dependency license review.
- Rollback or replacement strategy where applicable.

## Decision

The **owner authorization gate is CLOSED** for the scope above. Automated validation remains tracked in the M0.2 audit and M0 acceptance report. The migration and redistribution decisions and candidate notice evidence are tracked in the [Legacy Reuse License Record](legacy-reuse-license-record.md).
