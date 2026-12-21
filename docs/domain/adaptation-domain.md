# Cross-Media Adaptation Domain

## Source and derived works

Source Work is the original intellectual work. Derived Work is a separate adapted work. Never mutate the source to represent adaptation. Each derived segment retains explicit source mapping and adaptation decisions.

## Novel-to-screenplay workflow

1. Ingest files and create stable source segments (chapter, paragraph, dialogue, scene).
2. Extract Story Bible: characters, relationships, events, timeline, world rules, themes, motifs, foreshadowing.
3. Create Adaptation Brief: target medium, format, episode count, duration, audience, tone, fidelity, production constraints.
4. Select policy:
   - STRICT: preserve plot facts/relationships; changes require approval.
   - BALANCED: allow compression, rearrangement, limited merging with rationale.
   - CREATIVE: allow reinterpretation while preserving declared core elements.
5. Create season/episode/scene breakdown.
6. Generate scenes independently with context retrieval and source references.
7. Review fidelity, continuity, dramatic quality, character voice, production feasibility.
8. Apply targeted revisions while retaining versions and mappings.

## Mapping relations

DIRECT: derived segment directly represents source.
EXPANDED: elaborates a source segment.
MERGED: multiple source segments combined.
SPLIT: one source segment represented by multiple derived segments.
MODIFIED: source material materially changed.
ORIGINAL: new material without direct source segment.
OMITTED: source material intentionally excluded with rationale.

Mappings include source segment IDs, derived artifact/version/segment IDs, relation type, rationale, confidence/review status, and authorizing decision.

## Retrieval and review

Do not put an entire novel into an Agent prompt. Retrieve relevant source segments, Story Bible facts, prior episode/scene context, unresolved foreshadowing, and approved decisions. Every source fact carries provenance.

STRICT mode blocks unapproved MODIFIED/OMITTED mappings. BALANCED/CREATIVE still require rationale and review for material changes. Automated checks are advisory; human approval governs exceptions.