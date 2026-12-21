# ADR-0006: S3-Compatible Object Storage

- Status: Proposed
- Date: 2026-12-21

## Decision

Use S3-compatible object storage such as RustFS for local/self-hosted deployments and managed S3 where appropriate. Go owns Asset metadata/access policy; storage owns bytes; Python accesses scoped workspace operations only.

## Consequences

Use opaque keys, checksums, versioning/lifecycle, short-lived credentials, and explicit upload validation.