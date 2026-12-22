# M0 Acceptance Report — Architecture Foundation

Date: 2026-12-22  
Target repository: https://github.com/Sakuya1998/ai-creative-studio  
Legacy source: https://github.com/Sakuya1998/ai-content-platform@8689bf262d59c743753af14175e40df5623dc258

## Executive decision

**M0 is accepted as the Architecture Foundation milestone.** Product architecture, ownership boundaries, ADR governance and M0.3 executable contracts are complete. The legacy audit is also complete and has produced explicit component-level migration exclusions and security remediation gates.

M0 acceptance does **not** certify that the legacy repository is production-buildable or that every legacy component is suitable for reuse. M1 may proceed using the clean target architecture. Legacy assets may be ported only after they pass the [per-component reuse gates](../migration/migration-plan.md#component-reuse-gates).

## 1. Passed — target repository

| Area | Evidence | Result |
|---|---|---|
| Product/architecture baseline | Architecture RFC, domain model, schema overview, Go/Python boundary, roadmap | Passed as documented design |
| Go/Python ownership | Go owns business state, scheduling, ProviderTask, Tool/Workspace/Memory authorization; Python owns Agent graph/checkpoint internals | Passed as architecture decision |
| ADR governance | ADR-0001, 0002, 0003, 0005–0012 Accepted; ADR-0004 Deferred with owner and M1 evidence gate | Passed |
| Contract freeze | M0.3.1–M0.3.11, schemas, fixtures, OpenAPI, messaging semantics, shared scenarios | Passed as contract assets |
| JSON Schema | 23 positive/negative checks | Passed |
| OpenAPI | 10 operations parsed; local references resolved | Passed |
| Go contract tests | Target repository `go test ./...` | Passed |
| Go dependency integrity | Target repository `go mod verify` | Passed |
| Python contract tests | 27 tests | Passed |
| Cross-language drift | 29 schema payload fields represented in Go and Python | Passed |
| Target clean-checkout CI | [Run 50961045950](https://github.com/Sakuya1998/ai-creative-studio/actions/runs/50961045950) | Passed |

The target contract workflow used Go 1.24.13 and CPython 3.12.16. This evidence applies to the target contract suite, not to the legacy repository.

## 2. Passed — M0.2 audit deliverables

- Pinned and inventoried the complete legacy tree at `8689bf262d59c743753af14175e40df5623dc258`.
- Mapped Go modules, 73 OpenAPI route entries, principal control/runtime SQL domains and event concepts.
- Produced component-level reuse/refactor/rebuild/retire decisions.
- Owner explicitly authorized reuse of legacy source, tests, prompts, schemas/contracts and migration assets on 2026-12-22. See [reuse authorization](../migration/legacy-reuse-authorization.md).
- Ran a dedicated hosted validation workflow against the exact pinned revision: [pinned legacy validation run](https://github.com/Sakuya1998/ai-creative-studio/actions/runs/50961830070).

## 3. Legacy validation findings — migration gates, not hidden passes

| Check | Actual result | Migration consequence |
|---|---|---|
| Go module verification | Passed | go.mod/go.sum are internally verifiable |
| Go race tests / vet | Failed: imports reference absent `internal/modules/project/memory` | Do not port the legacy Go project/memory module as a working subsystem; rebuild behind target Memory API |
| Python dependency installation | Passed with locked uv environment | Lock can be resolved on Python 3.14 |
| Python strict source compilation | Passed on Python 3.14.11 | No syntax blocker for declared Python >=3.14; old comma-separated except syntax is valid for the declared runtime |
| Ruff | Passed | Lint is clean under the legacy Ruff configuration |
| Architecture boundary checker | Passed | Existing static boundary rules pass |
| Python pytest | Failed during collection: 19 errors, caused by missing `agent_runtime.workflows.novel.memory` imports | Novel memory package is incomplete at this revision; rebuild it against Go Memory/Workspace contracts |
| Docker Compose config | Passed | Compose YAML parses |
| Runtime image | Failed: `apps/runtime/Dockerfile` is absent | Rebuild runtime image in target repository |
| Control image | Failed: missing Go project/memory package | Do not port as a working service |
| Go govulncheck | Completed with no reported Go vulnerability findings | Go dependency source scan did not report known vulnerabilities |
| Python pip-audit | Found 18 advisory records across 6 packages | Candidate upgrades, exclusions and fresh audit are recorded in the [legacy Python dependency review](../migration/legacy-python-dependencies/README.md) |
| Source SBOM | Generated successfully, CycloneDX JSON, 95,601 bytes | SBOM evidence retained as workflow artifact |
| Gitleaks | Four historical generic-api-key matches, manually reviewed as sample/test placeholders | No live credential was confirmed; do not copy secrets or production .env files |
| Dependency license inventory | Historical rerun produced 134 Python entries and an empty Go file. A follow-up matched 85 Go and 136 third-party Python entries against the source SBOM. [License inventory](../migration/m0.2-license-inventory.md) | Verify third-party licenses and notices for components selected for reuse |

Python vulnerability findings:
- `urllib3 2.7.0`: 3 advisory records; fix 2.8.0.
- `certifi 2026.7.22`: 2 records; fix 2026.10.18.
- `langgraph-sdk 0.4.2`: 2 records; fixes 0.4.4 / 0.4.6.
- `opentelemetry-api 1.44.0`: 2 records; fixes 1.45.1 / 1.45.2.
- `orjson 3.12.0`: 8 records; pip-audit did not report a fix version.
- `setuptools 84.0.0`: 1 record; fix 84.1.0.

These are 18 advisory records, not necessarily 18 distinct CVEs. Do not carry the vulnerable locked versions into the target dependency set without remediation and a fresh audit.

## 4. Deferred to later milestones

| Item | Status | Owner / gate |
|---|---|---|
| RocketMQ server/client compatibility, FIFO/message-group, retry/DLQ and fault-injection PoC | Deferred | Platform Engineering. [ADR-0004](../adr/ADR-0004-rocketmq.md) gates the M1 broker implementation. |
| Concrete S3-compatible storage vendor/topology | Deferred | Platform Engineering; M1 evaluation |
| Deep Agents/LangGraph exact production version matrix and checkpoint adapter compatibility | Deferred | Agent Engine; M3 implementation gate |
| Database-backed concurrent Inbox/Outbox and fencing tests | Deferred | Go Platform; M1 |
| Hash-enforced Python package installation | Deferred hardening | Platform Engineering |
| Candidate-specific third-party license and notice review for selected components | Open compliance gate | Platform Engineering / Repository Owner. The license inventory is complete; public redistribution scope is recorded in the [legacy reuse license record](../migration/legacy-reuse-license-record.md). |
| Python dependency vulnerability remediation | Scoped candidate audited. Review and re-audit the dependency set selected for each component. | Agent Engine / Platform Engineering |

## 5. Formal M0 exit decision

- M0.1 Product & Architecture Baseline: **Passed**.
- M0.2 Legacy Repository Audit: **Passed as an audit**, including executable validation and explicit failure classification.
- M0.3 Contract Freeze: **Passed**; target hosted contract CI passed.
- Overall M0: **Accepted**.

M1 can begin on the clean target baseline. Legacy components with failed tests/builds or unresolved security/license issues are excluded until repaired or rebuilt. No legacy SQL migration is applied as the target database baseline.

M0 does not mean production Go services, Python Agent runtime, database migrations, RocketMQ infrastructure, object storage or multimodal generation have been implemented. Those belong to M1 and later.
