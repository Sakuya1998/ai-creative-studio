# ADR-0011: Feedback and Generation Attempt Lineage

- Status: Accepted
- Date: 2026-12-21

## Decision

Represent Feedback independently from generation. Creative regeneration creates a new Generation Attempt linked to feedback, input snapshot, configuration versions, and resulting Artifact Version. Technical retries preserve idempotency identity where safe.

## Consequences

Users can compare candidates, target a scene/segment, and restore prior versions. Regeneration never overwrites prior output.