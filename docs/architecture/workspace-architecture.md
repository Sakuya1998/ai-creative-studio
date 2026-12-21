# Workspace and Asset Architecture

Workspace is a logical permissioned namespace. Asset is a business metadata record. Object storage stores bytes, not authorization. Artifact Version references Assets and structured content. Agent filesystem is a scoped execution view, not a host mount.

## Access path

Agent Engine requests access through Workspace adapter. Go validates tenant, project, work item, and tool permissions, then issues short-lived scoped access or proxies operations. Avoid long-lived bucket credentials in Python.

## Object identity

Use opaque keys, not user-controlled paths. Record storage provider, bucket, key, version/etag, checksum, size, MIME type, encryption metadata, lifecycle, and scan status. Never expose raw bucket paths as public IDs.

## Upload and ingestion

1. Create upload intent in Go.
2. Authorize short-lived upload URL or multipart session.
3. Upload to object storage.
4. Complete and verify checksum/size.
5. Scan and validate media type.
6. Register Asset metadata and attach to project/artifact.
7. Emit asset-ready event.

## Agent workspace

Expose task-specific roots only. Enforce path normalization, traversal prevention, file size/MIME allowlists, quotas, and audit. Temporary files have retention/promotion rules. Only validated outputs become durable Assets.