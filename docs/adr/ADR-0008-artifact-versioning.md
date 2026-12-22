# ADR-0008: Typed Artifacts and Immutable Versions

- Status: Accepted
- Date: 2026-12-21

## Decision

Use common Artifact identity and immutable Artifact Versions with typed, schema-versioned modality payloads. Binary data is represented by Asset references.

## Consequences

Edits/generations create new versions; history is preserved. Modality schemas avoid a giant untyped JSON document.