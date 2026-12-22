# Legacy Python dependency reuse candidate

This candidate for issue #3 was derived from `apps/runtime/pyproject.toml` and `apps/runtime/uv.lock` in `ai-content-platform@8689bf262d59c743753af14175e40df5623dc258`. It retains the legacy runtime requirements and `dev` extra for dependency evaluation and excludes the optional `migration` extra. The target Agent Engine selects its production dependencies separately through the M3 compatibility gate in [ADR-0002](../../adr/ADR-0002-agent-runtime-stack.md).

## Disposition

| Package | Legacy pin | Candidate decision |
|---|---|---|
| `urllib3` | `2.7.0` | Upgrade to `2.8.1`. |
| `certifi` | `2026.7.22` | Upgrade to `2026.11.20`. |
| `langgraph-sdk` | `0.4.2` | Upgrade to `0.4.17`, which switches its JSON dependency to `meteorjson`. |
| `opentelemetry-api` | `1.44.0` | Upgrade to `1.46.2` and re-lock the related OpenTelemetry packages together. |
| `setuptools` | `84.0.0` | Upgrade the locked dependency and pin the build-system requirement to `84.2.1`. |
| `orjson` | `3.12.0` | Exclude. `3.13.0` still returned eight advisory records with no fix version. `langgraph-sdk 0.4.17` and `langsmith 0.18.2` use `meteorjson 3.13.0`. Excluding the `migration` extra removes the remaining path through ChromaDB. |

The `migration` extra provided ChromaDB and the SQLite checkpointer. Both remain outside this candidate. Any future reuse of that extra needs a separate dependency decision and audit. The legacy build and test failures and the per-component security and license gates still apply. See the [migration plan](../migration-plan.md#component-reuse-gates).

## Scan evidence

On December 22, 2026, `pip-audit 2.10.1` queried the PyPI advisory service for **99 locked package/version pairs** and reported **zero known advisories and zero skipped packages**. The [report](pip-audit.json) combines both audit passes so versions behind platform and Python markers are included. The scan covers registry entries in the [candidate lock](uv.lock), including development packages. It is a point-in-time check against the advisory database.

`uv 0.12.1` verified the lock. A locked dependency install and `uv pip check` passed for 97 packages on Windows x86-64 with CPython 3.14.6. Application and container validation remain separate reuse gates.

## Reproduce the scan

Run from this directory with `uv 0.12.1` and CPython 3.14.6. The script audits the pins directly and exits nonzero if it finds advisories or cannot account for every locked registry version.

```sh
uv lock --locked
python audit.py fresh-report.json
```

Candidate `uv.lock` SHA-256 with LF line endings is `f2f04c1497d42663bd5d564667c5288e64d0fd5af561cc52b747729579b8e58d`.
