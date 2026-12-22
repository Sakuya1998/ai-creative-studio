# Contract Index

## Frozen v1 design contracts

- [M0.3 Contract Freeze Record](m0.3-contract-freeze.md)
- [Agent Execution v1](agent-execution-v1.md)
- [Agent Session and Checkpoint v1](agent-session-checkpoint-v1.md)
- [Workflow and Job v1](workflow-job-contract-v1.md)
- [Tool, Workspace and Memory v1](tool-workspace-memory-v1.md)
- [Event Contracts](event-contracts.md)
- [Contract Versioning](contract-versioning.md)
- [Agent Runtime Overview](agent-runtime-contracts.md)

## M0.3 implementation increments

- [M0.3.5 Event Typed Models and Contract Drift Detection](m0.3.5-event-typed-models.md)
- [M0.3.6 Event Ingestion Reliability](m0.3.6-event-ingestion-reliability.md)
- [M0.3.7 Transactional Inbox / Outbox Persistence Contract](m0.3.7-inbox-outbox-persistence.md)
- [M0.3.8 Tool / Workspace / Memory OpenAPI and Security Conformance](m0.3.8-internal-api-openapi.md)
- [M0.3.9 RocketMQ Topology and Operations](m0.3.9-rocketmq-topology-and-operations.md)
- [M0.3.10 Cross-Language Semantic Conformance](m0.3.10-cross-language-semantic-conformance.md)
- [M0.3.11 Reproducible Dependency Validation](m0.3.11-reproducible-dependencies.md)

## Executable schemas and API specifications

JSON Schema and shared fixtures live under packages/contracts/; internal HTTP APIs are specified by [OpenAPI 3.1](../../packages/contracts/openapi/control-plane-internal-v1.yaml). Shared semantic scenarios are consumed by both Go and Python test suites. Build inputs are pinned by the Go checksum file and Python requirements lock.
