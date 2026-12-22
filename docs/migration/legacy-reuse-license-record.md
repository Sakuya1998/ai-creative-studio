# Legacy Reuse License Record

**Status** ? On 2026-12-22, the owner confirmed that migration can proceed by reusing and refactoring eligible owner-owned assets and confirmed the public redistribution scope. Candidate evidence is preliminary pending the dependency inventory and notice review in [issue #4][issue-4]. This record supports [issue #5][issue-5].

## Repository owner decision

The owner authorized reuse of eligible owner-owned assets in AI Creative Studio on 2026-12-22. The pinned tree has no root `LICENSE`, `NOTICE` or `COPYING` file. The Python project declares `license = { text = "MIT" }` in its metadata. [Owner authorization](legacy-reuse-authorization.md) ? [Pinned source][source] ? [Python manifest][python-manifest]

| Decision to record | Status |
|---|---|
| Migration approach | Proceed with direct reuse and refactoring of eligible owner-owned assets under the recorded authorization. |
| Repository-wide license text and copyright notice | Record separately when selected. Migration proceeds under the owner authorization. |
| Public redistribution scope | Confirmed. Legacy assets owned by the repository owner and adaptations of those assets may be publicly redistributed in source code, software packages, and container images. |
| Existing exclusions | See the [scope and limitations in the owner authorization](legacy-reuse-authorization.md#scope-and-limitations). |
| Evidence for the migration and redistribution decisions | Explicit owner confirmation in the project conversation on 2026-12-22. See the [owner authorization](legacy-reuse-authorization.md#authorization). |

Third-party components retain their own terms. Review the rights and notices for the third-party material included in each selected component or distribution.

## Candidate sources and third-party declarations

All paths in the table are relative to `Sakuya1998/ai-content-platform` at commit `8689bf262d59c743753af14175e40df5623dc258`. The entries identify migration candidates at area level. Before reuse, narrow each selected entry to the exact paths copied or adapted and record the destination, reviewed versions, applicable license and notice files, and restrictions for the intended distribution. [Pinned source][source] ? [Migration plan](migration-plan.md#component-reuse-gates)

| Candidate and pinned source paths | Observed third-party declarations | Restrictions and open checks |
|---|---|---|
| **Go platform, identity and execution** ? `apps/control/internal/transport/http/`, `apps/control/internal/modules/identity/`, `apps/control/internal/modules/execution/`, `apps/control/internal/modules/observability/` | The source SBOM reports `MIT` for `github.com/go-chi/chi/v5` `v5.2.5` and `github.com/jackc/pgx/v5` `v5.7.2`. The `pgx` entry also has a hash-only license label. | Resolve the extra `pgx` label and confirm the selected packages' dependency closure and applicable notices through #4. Retain required upstream notices for the shipped versions. |
| **Messaging and delivery patterns** ? `apps/control/internal/platform/messaging/`, `apps/runtime/agent_runtime/infrastructure/mq/` | The SBOM reports `Apache-2.0` for `github.com/apache/rocketmq-clients/golang/v5` `v5.1.4`. The Python inventory reports `UNKNOWN` for `rocketmq-python-client` `5.1.2`, and the SBOM entries lack license data for that version. | Verify license and notice files for the selected Go client. Resolve terms and notices for the exact Python distribution or select a reviewed replacement before reuse. |
| **Object storage** ? `apps/control/internal/platform/objectstorage/`, `apps/runtime/agent_runtime/infrastructure/storage/` | The SBOM reports `Apache-2.0` for the Go `github.com/aws/aws-sdk-go-v2/service/s3` module `v1.114.2`. | Review AWS SDK and other dependencies used by the selected adapter. Verify applicable upstream license and notice files for the distributed versions through #4. |
| **Agent checkpoint adapter** ? `apps/runtime/agent_runtime/infrastructure/postgres/checkpoints.py` | The file imports `langgraph.checkpoint` APIs. The Python inventory lists `MIT` for `langgraph-checkpoint` `4.2.0` and `LGPL-3.0-only` for the runtime's `psycopg` `3.3.6`, `psycopg-binary` `3.3.6` and `psycopg-pool` `3.3.3`. | Verify upstream notices for the chosen checkpoint library. If a target package or image ships these drivers, review the exact artifacts and the LGPL and bundled-library obligations before distribution. |
| **Prompt governance and prompt assets** ? `apps/control/internal/modules/governance/`, `apps/runtime/agent_runtime/prompts/`, `infra/migrations/migrations/seeds/prompts/catalog.v1.json`, `tools/seed/platform_prompt_seed.py` | The dependency artifacts do not establish rights for individual prompt texts or examples. | Confirm the source and rights for each selected text or fixture. Preserve any applicable attribution and provider terms. Exclude content with unresolved provenance. |
| **Schemas, contract examples and tests** ? `packages/contracts/contracts/`, `apps/runtime/tests/` | The Python inventory reports `MIT` for `jsonschema` `4.26.0`. File-level provenance for individual schemas, examples and fixtures remains unverified. | Check the selected assets for borrowed material, preserve applicable notices, and verify dependency terms for the selected tooling. Use the target contracts as the implementation baseline. |

The declarations come from the [Go module manifest][go-manifest], [Go checksums][go-sum], [Python manifest][python-manifest], [Python lockfile][python-lock], [dependency license inventory][inventory] and [source SBOM][sbom]. They are findings for the audited revision. Verify the upstream texts and notices for the versions selected for migration.

## Exclusions and outstanding evidence

- `skills-lock.json` identifies third-party tools under `.agents/skills/` from `intellectronica/agent-skills`, `nextlevelbuilder/ui-ux-pro-max-skill` and `vercel-labs/agent-skills`. Keep those bundled skills, scripts and datasets out of legacy reuse unless their exact upstream versions and terms are reviewed separately. [Pinned skills lock][skills-lock]
- Rebuild deployment tooling and review the actual base images, shipped images and their notices separately. Use clean Go-owned migrations for the target database. The reuse exclusions include the legacy Python business scheduler, secrets and real user data. [Migration plan](migration-plan.md) ? [Owner authorization](legacy-reuse-authorization.md)
- The hosted run uploaded a zero-byte `go-licenses.csv` and 134 entries in `python-licenses.json`, including the first-party `ai-content-platform` entry. Dependency coverage, reconciliation against the SBOM and applicable notices are tracked in #4. Record notice text or file references for the third-party material in each selected component and distribution. [Pinned validation run][run] ? [Dependency license inventory][inventory] ? [issue #4][issue-4]

[issue-4]: https://github.com/Sakuya1998/ai-creative-studio/issues/4
[issue-5]: https://github.com/Sakuya1998/ai-creative-studio/issues/5
[source]: https://github.com/Sakuya1998/ai-content-platform/tree/8689bf262d59c743753af14175e40df5623dc258
[go-manifest]: https://github.com/Sakuya1998/ai-content-platform/blob/8689bf262d59c743753af14175e40df5623dc258/apps/control/go.mod
[go-sum]: https://github.com/Sakuya1998/ai-content-platform/blob/8689bf262d59c743753af14175e40df5623dc258/apps/control/go.sum
[python-manifest]: https://github.com/Sakuya1998/ai-content-platform/blob/8689bf262d59c743753af14175e40df5623dc258/apps/runtime/pyproject.toml
[python-lock]: https://github.com/Sakuya1998/ai-content-platform/blob/8689bf262d59c743753af14175e40df5623dc258/apps/runtime/uv.lock
[skills-lock]: https://github.com/Sakuya1998/ai-content-platform/blob/8689bf262d59c743753af14175e40df5623dc258/skills-lock.json
[run]: https://github.com/Sakuya1998/ai-creative-studio/actions/runs/50961830070
[inventory]: https://github.com/Sakuya1998/ai-creative-studio/actions/runs/50961830070/artifacts/17505169853
[sbom]: https://github.com/Sakuya1998/ai-creative-studio/actions/runs/50961830070/artifacts/17506352635
