# Workflow Engine Design

## Boundary

Workflow Definition describes a business process. Workflow Run is one execution. Work Item is a unit of work. Job is a scheduler lease. Agent Graph is an internal implementation of an Agent assignment. Business workflow must remain understandable if Python graph internals change.

## Suggested states

Workflow Run: draft, queued, running, waiting_input, waiting_review, partially_completed, completed, failed, cancelled.

Work Item: pending, ready, queued, running, waiting_input, waiting_review, succeeded, failed, cancelled, skipped.

Job: queued, leased, running, retry_wait, succeeded, failed, cancelled, expired.

Transitions are explicit and validated in Go. Clients and Python workers cannot arbitrarily set status.

## Scheduler responsibilities

Select eligible work by priority/quota/capability; create leases with expiry and monotonically increasing fencing tokens; process heartbeat/progress; enforce deadline/cancel/retry; reject stale results; publish commands and consume events via Outbox/Inbox.

## Retry semantics

Technical retry repeats the same logical operation with idempotency identity where safe. Creative retry creates a new Generation Attempt with explicit feedback/input/configuration. Provider retry follows provider idempotency and reconciliation; unknown submissions are reconciled before resubmission where duplicate billing is possible.

## Human interaction

Review/approval changes business state to waiting_review. Python may checkpoint at an interrupt. Go records review and issues resume command after user input. Checkpoint is not the review record.

## MVP

Use generic Workflow and Work Item primitives with a small set of versioned [text scenario templates](../domain/text-creation-scenarios.md). Original workflows start from a Creative Brief. The adaptation workflow adds a selected source, adaptation policy and provenance review. Validate the lifecycle primitives before introducing a visual workflow designer.