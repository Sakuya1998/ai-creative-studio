# Data Ownership and Persistence Boundaries

## Source of truth

Go services own product/business records. Python owns Agent execution checkpoints and runtime-local session state. Object storage owns binary bytes, not authorization. RocketMQ is transport, not a system of record.

## Access matrix

| Data | Go | Python | Object store |
|---|---|---|---|
| Project/Brief/Team | Read/write | API read | No |
| Role/Skill/Agent definitions | Read/write | Resolved read-only manifest | Optional skill files |
| Workflow/Job state | Read/write | Command/API read; report events | No |
| Agent checkpoint | No direct write | Read/write | Optional backup |
| Artifact metadata/version | Read/write | Propose via API/event | Content bytes |
| Asset metadata/ACL | Read/write | Scoped API | No |
| Asset bytes | Authorize upload/download | Scoped temporary access | Read/write |
| Durable memory | Read/write | Scoped API | Optional attachments |
| Provider secrets | Govern | Never direct | No |

## Database roles

Go role owns/migrates business schemas. Python role owns checkpoint schema only. Migration credentials differ from runtime credentials. Avoid broad public schema grants.

## Consistency

Use Outbox in same transaction as business change. Consumers use Inbox/idempotency. Cross-service updates are asynchronous and observable. Do not use distributed SQL transactions across Go/Python.

## Recovery

Back up business data and checkpoints under separate RPO/RTO. Coordinate object versioning/replication with DB backup for artifact integrity. Document restore order and orphan reconciliation.