# Capability Model: Role, Skill, Agent, Tool

## Role

Reusable professional identity and responsibility contract. Fields: key, name, domain, description, responsibility scope, expected inputs/outputs, evaluation criteria. Examples: novelist, screenwriter, director, storyboard artist, composer, editor, continuity supervisor.

## Skill

Versioned procedure or knowledge package. May include instructions, reference material, examples, output schema, quality rubric, and required capabilities. Skills compose across Agents; a Skill is not a running process.

## Agent Definition

Executable configuration: system instructions, model policy, graph/harness type, supported task types, default Skills, allowed Tool references, context policy, budget, output contract. Published versions are immutable.

## Agent Assignment

Binds a version-pinned Agent Definition to a Role in a project/team/work item. Includes scope, priority, input/output contract, selected Skills, Tool grants, and owner.

## Tool

An operation, not an identity. It has stable name/version, input/output schema, permission scope, side-effect classification, idempotency strategy, timeout, rate limit, and audit policy. Expose through Go Tool Gateway or another governed service.

## Registry

Platform owns metadata and version publication. Agent Engine receives a resolved immutable execution manifest. In-flight work must not silently pick up newly published versions.