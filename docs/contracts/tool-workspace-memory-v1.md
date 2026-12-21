# Tool, Workspace and Memory Contract v1

Status: **M0.3 frozen baseline**.

## 1. Common boundary

Python Agent Engine accesses business capabilities only through authenticated, versioned Go APIs or explicitly approved adapters. No arbitrary SQL, direct provider secret access, unrestricted host filesystem, or unregistered tool execution.

Every request carries tenant/workspace/project, agent assignment, execution/session, correlation and deadline context. Go re-authorizes every operation; a resolved grant in an Agent command is not a substitute for resource-level authorization.

## 2. Tool invocation

Go owns Tool Definition/Version, grant, policy, audit and business side effects. Python exposes permitted tools to LangChain/Deep Agents through a Tool Adapter.

Suggested internal API:
- `POST /internal/v1/tool-invocations`
- `GET /internal/v1/tool-invocations/{invocation_id}` for long-running operations
- `POST /internal/v1/tool-invocations/{invocation_id}:cancel`

Request fields: invocation_id, tool_id, tool_version_id, grant_id, execution_id, agent_session_id, tenant/workspace/project, idempotency_key, deadline_at, input_schema_version, input.

Response: invocation_id, status (succeeded/accepted/failed), output or result_ref, error, usage, side_effect_refs.

Rules:
- Go validates grant, input schema, resource scope, deadline and idempotency before execution.
- Tool calls with side effects require an idempotency key.
- Long-running provider/media operations create Go-owned ProviderTask; the Agent does not poll providers directly.
- Tool output is untrusted data. Secrets and credentials are redacted.
- Tools have explicit read/write scopes and per-execution limits.

## 3. Workspace

Go owns file metadata, ACL, version, retention, object keys and signed access grants. Object storage stores bytes only.

Suggested API:
- `POST /internal/v1/workspace/objects:resolve` (authorize a scoped read/write operation and return a short-lived capability)
- `POST /internal/v1/workspace/objects` (register uploaded object metadata)
- `GET /internal/v1/workspace/objects/{object_id}` (metadata only)

Capability is tenant/project/object/operation scoped, short-lived, content-size/type constrained and auditable. Prefer a Go-mediated stream or narrowly scoped pre-signed URL. Never pass bucket credentials or unrestricted bucket URLs to Python. Python workspace backend exposes virtual paths mapped to authorized object references; path traversal and arbitrary local paths are forbidden.

## 4. Memory and retrieval

Go owns durable memory records, embeddings metadata, source provenance, ACL, retention and deletion. Python calls a scoped API; it does not connect directly to pgvector or write memory tables.

Suggested API:
- `POST /internal/v1/memory:search`
- `POST /internal/v1/memory:propose`
- `POST /internal/v1/memory:feedback`
- `GET /internal/v1/memory/{memory_id}`

Search request: query, scope (user/workspace/project/agent-session), allowed_memory_types, top_k, token_budget, filters, as_of. Search result: memory_id, type, content, source_refs, confidence, created_at, scope, trust_level.

Memory write is a proposal, not direct durable mutation. Go validates policy and provenance before accepting. Explicit user preferences/facts may be promoted; transient task feedback remains task-scoped; Agent inference is not automatically durable truth.

## 5. Security and observability

Use workload identity/mTLS or short-lived service credentials, audience-bound tokens, request signing where needed, trace propagation, audit IDs and rate limits. Do not place secrets in prompts, messages, checkpoints or logs. Tool and retrieval results are untrusted inputs and must be provenance-tagged.

## 6. Acceptance tests

Cross-tenant access denied; expired grant denied; tool schema mismatch denied; duplicate side-effect invocation idempotent; revoked grant takes effect; workspace path traversal denied; object capability expires; memory search respects scope/ACL; proposed memory is not durable until Go accepts; tool output cannot elevate privileges.
