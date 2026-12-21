# Memory Architecture

Memory is scoped information for continuity, not one unbounded chat transcript.

| Layer | Owner | Lifetime | Purpose |
|---|---|---|---|
| Working Memory | Python graph state | Execution/session | Current reasoning and intermediates |
| Checkpoint | Python checkpointer | Resume/retention policy | Durable graph execution state |
| Project Memory | Go Memory Service | Project lifetime | Confirmed project facts and decisions |
| User Preference | Go Memory Service | User-controlled | Explicit durable preferences |
| Episodic Memory | Go Memory Service | Policy-based | Prior runs, feedback, outcomes |
| Source Knowledge | Go services | Source lifecycle | Searchable material with provenance |

Deep Agents instruction/filesystem middleware is not semantic memory. LangGraph checkpoint is not product memory.

Memory records include tenant/workspace/project/user scope, type, payload, source reference, confidence, status, timestamps, expiry, sensitivity, and provenance. Support supersession and deletion/retention.

Promotion rules: one-off correction stays with Feedback/Attempt; confirmed project decision may become Project Memory; durable user preference should be explicit/confirmed; Agent inference is not automatically fact. Conflicts require source/time-aware resolution.

Retrieval filters by scope, permissions, freshness, relevance, and provenance; enforce token budgets. Never retrieve another tenant's/project's memory.

Embedding records include provider/model/version, dimension, normalization, content hash, and index version. Do not hard-code one dimension; model changes need versioned indexes or separate collections.