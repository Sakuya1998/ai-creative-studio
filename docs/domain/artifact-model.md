# Artifact and Version Model

## Artifact

Stable identity for a creative deliverable. Suggested fields: id, tenant_id, workspace_id, project_id, artifact_type, medium, title, status, current_version_id, created_by, timestamps, metadata_schema_version.

Examples: manuscript, Story Bible, series outline, episode breakdown, screenplay scene, lyric, arrangement, image, video, audio episode, storyboard.

## Artifact Version

Immutable after finalization. Suggested fields: id, artifact_id, version_number, parent_version_id, generation_attempt_id, content_format, content_ref or structured_content, schema_version, checksum, change_summary, created_at, created_by, review_status.

Small structured text may live in PostgreSQL; large/binary content should reference Workspace Assets. Keep a stable envelope and validate modality payloads.

## Lineage

An edit or creative regeneration creates a new version. Preserve parent_version_id and generation_attempt_id. Branching supports candidate A/B/C outputs without overwriting current accepted version. Promotion is explicit.

## Feedback and Review

Feedback targets an artifact or exact version and includes category, severity, instruction, selected span/scene, reference attachment, and author. Review records criteria, evaluator, result, evidence, and structured findings. Feedback is not a generation attempt.

## Generation Attempt

Capture attempt type, target artifact/version, input snapshot, feedback IDs, prompt/skill/agent versions, provider/model route, parameters, seed if supported, reference assets, idempotency key, status, usage/cost, timestamps, and errors. Append reconciliation records rather than rewriting completed history.