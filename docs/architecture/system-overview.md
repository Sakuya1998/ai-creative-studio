# System Overview

| Component | Responsibility | Source of truth |
|---|---|---|
| Web App | Creative workspace and review UX | Client state only |
| Go Control API | Auth, tenancy, domain APIs | Business records |
| Creative Domain | Projects, briefs, teams, artifacts | Creative lifecycle |
| Workflow Engine | Definitions, runs, work items | Workflow state |
| Job Scheduler | Queueing, leases, retries, cancellation | Job lifecycle |
| Provider Governance | Credentials, routing, budgets, usage | Provider policy/tasks |
| Memory Service | Scoped durable memory | Memory records |
| Workspace Service | File access and metadata | Asset metadata/ACL |
| Python Agent Engine | Planning and graph execution | Agent checkpoints |
| RocketMQ | Asynchronous transport | Messages only |
| PostgreSQL | Transactional persistence | Per-schema owner |
| S3-compatible store | Binary objects | Object bytes |

## Request path

1. User creates a project and brief through Go.
2. Go validates permissions and stores business state.
3. Team planning resolves version-pinned Role, Skill, Agent, and Tool assignments.
4. Workflow Engine creates a Workflow Run and Work Items.
5. Scheduler creates a Job and publishes a command through Outbox.
6. Python consumes the command, obtains scoped context, and starts/resumes an Agent Session.
7. Agent Engine emits progress, input-required, proposal, and terminal events.
8. Go validates event ownership and fencing token, updates business state, and persists artifact metadata.
9. User reviews the artifact and submits Feedback.
10. Creative regeneration creates a new Generation Attempt and Artifact Version.

## Long-running media path

Agent requests a media capability. Go authorizes and creates a Provider Task. An adapter submits the job and records provider task identity. Webhook/poll reconciliation updates state. Output is validated, imported into object storage, and registered as an Asset. Agent receives a stable task/result reference.

## Deployment

Start with separately deployable Go API/worker and Python Agent Engine processes. PostgreSQL, RocketMQ, and S3-compatible storage are shared infrastructure. Scale API, scheduler, and Agent workers independently. Keep local Compose supported.

## Failure domains

Go restart must not lose Workflow state. Python restart should resume from durable checkpoint when safe. Duplicate message delivery must not duplicate transitions. Duplicate provider callbacks must not duplicate asset imports or charges. Storage outages must leave operations retryable.