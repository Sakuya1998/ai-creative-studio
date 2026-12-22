# ADR-0012: Source and Derived Work Provenance

- Status: Accepted
- Date: 2026-12-21

## Decision

Model original and adapted works separately. Store typed mappings between source and derived segments: direct, expanded, merged, split, modified, original, omitted.

## Consequences

Adaptation decisions become reviewable/auditable. Retrieval provides source evidence without loading entire works into Agent context.