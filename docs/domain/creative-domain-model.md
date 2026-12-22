# Creative Domain Model

## Core concepts

- Workspace: tenant-scoped collaboration boundary.
- Creative Project: container for goal, brief, team, workflow runs, artifacts, and project memory.
- Creative Brief: outcome, audience, medium, constraints, style, references, acceptance criteria, budget.
- Creative Team: versioned set of assignments.
- Role: professional identity/responsibility, e.g. novelist, screenwriter, director, composer, editor.
- Skill: reusable method, e.g. character design, screenplay formatting, continuity review.
- Agent Definition: executable configuration, versioned independently of assignments.
- Agent Assignment: binds Agent Definition to Role, scope, skills, tools, and policy.
- Tool Definition: registered operation with schema, permissions, timeout, idempotency, audit policy.
- Workflow Definition/Run: business process and execution instance.
- Work Item: assignable unit of work.
- Artifact/Artifact Version: creative deliverable and immutable revision.
- Feedback/Review: human or automated evaluation and actionable direction.
- Generation Attempt: one intentional production attempt with reproducible inputs and usage.
- Asset: binary or external media resource.
- Source Work/Derived Work/Source Mapping: provenance-aware transformation.
- Memory: scoped durable context.

## Capability separation

Role answers "what professional responsibility?" Skill answers "what repeatable method?" Agent answers "what executable configuration?" Tool answers "what operation?" Do not collapse these into profession-specific Agent classes.

## Team assignment

Support AUTO and MANUAL modes. AUTO proposes assignments using brief, medium, task type, capability metadata, and policy. MANUAL lets user choose/edit. Pin Agent Definition and Skill versions so in-flight work does not silently change.

## Artifact polymorphism

Use common Artifact and Artifact Version envelope plus typed content schemas for text, screenplay, image, audio, video, music project, and production data. Avoid a giant untyped JSON blob. Validate modality payload against versioned schemas. The [text creation scenarios](text-creation-scenarios.md) describe the initial text deliverables and their review targets.

## Aggregate ownership

Project owns project settings and associations. Workflow Run owns execution lifecycle. Artifact owns identity/version sequence. Generation Attempt owns one production attempt. Asset owns storage metadata. Source Mapping owns provenance relations.