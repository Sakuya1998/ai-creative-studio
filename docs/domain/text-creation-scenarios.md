# Text Creation Scenarios

These scenarios are planned for M5. Track implementation in the [roadmap issue](https://github.com/Sakuya1998/ai-creative-studio/issues/47).

## Project entry and shared workflow

Original projects start with a Creative Brief. The selected template sets brief fields, workflow steps, review criteria and a versioned output schema. Users can attach notes and references when they have them. Adaptation projects select a version of a Source Work and specify adaptation policy before generation. A fact citation in an article points to evidence. A Source Mapping records the transformation from a source segment to a derived segment.

All templates use the same Workspace, Workflow Run, Work Item and Agent Assignment primitives. Artifact Versions capture deliverables and revisions. Review records a decision, Feedback identifies work to change, and Generation Attempt records the inputs and outcome of a generation run. A template can target a chapter, passage, channel variant, verse or node for revision.

## First batch

The first batch exercises long-form continuity, structured scenes, evidence-based writing and channel-specific variants.

| Scenario | Starting input and deliverable | Scenario-specific acceptance | Issue |
|---|---|---|---|
| Original novels | Story brief or premise → character and world notes, outline and chapter drafts | Draft and review a chapter, then revise it for continuity while preserving other chapters and version history. | [#54](https://github.com/Sakuya1998/ai-creative-studio/issues/54) |
| Original screenplays | Original premise or treatment → outline and scenes with action and dialogue | Generate and review structured scenes and revise one selected scene. | [#55](https://github.com/Sakuya1998/ai-creative-studio/issues/55) |
| Articles and columns | Topic, readers and optional reference materials → article with sections and citations where applicable | Trace a factual claim to its reference, flag unverified statements and revise a selected section. | [#62](https://github.com/Sakuya1998/ai-creative-studio/issues/62) |
| Brand and marketing copy | Brand, audience, campaign goal and channels → channel variants | Generate at least two variants from one brief. Validate channel constraints and approve a revision of one variant. | [#63](https://github.com/Sakuya1998/ai-creative-studio/issues/63) |

## Follow-on templates

| Scenario | Starting input and deliverable | Scenario-specific acceptance | Issue |
|---|---|---|---|
| Narrative nonfiction | Subject brief and optional interview or reference material → profile, feature, memoir or biography excerpt | Trace quotations and timeline claims to supporting material or flag them for verification. | [#64](https://github.com/Sakuya1998/ai-creative-studio/issues/64) |
| Instructional writing | Audience level, learning objectives and prerequisites → lesson, tutorial or guide with examples or exercises | Trace objectives to teaching content and verify that revisions keep explanations, exercises and answers consistent. | [#65](https://github.com/Sakuya1998/ai-creative-studio/issues/65) |
| Speeches and spoken scripts | Audience, occasion, tone and duration → speech, narration or podcast monologue | Estimate duration at a configurable delivery pace, review pacing cues and shorten one section. | [#66](https://github.com/Sakuya1998/ai-creative-studio/issues/66) |
| Poetry and lyrics | Theme, images and form constraints → structured poem or lyric draft | Generate a poem and lyrics from two briefs. Review line and stanza structure and compare a targeted revision. | [#67](https://github.com/Sakuya1998/ai-creative-studio/issues/67) |
| Games and interactive narratives | Setting, characters and quest objective → dialogue and branch graph | Walk two reachable endings, validate branch targets and conditions, and revise one node. | [#68](https://github.com/Sakuya1998/ai-creative-studio/issues/68) |

The spoken-script and lyric deliverables are text. Audio tracks and musical arrangements belong to the M6 workflows.

## Adaptation validation

Use a synthetic novel and run the [novel-to-screenplay adaptation workflow](adaptation-domain.md). Verify stable source anchors, an approved adaptation policy, and traceable mappings from revised scenes to the source version and segments. The end-to-end acceptance test covers the source import, adaptation brief, review, and revision paths. See [#56](https://github.com/Sakuya1998/ai-creative-studio/issues/56).

## Shared acceptance

- Start each template independently from the shared [Web workspace](https://github.com/Sakuya1998/ai-creative-studio/issues/39). Original creation requires only the brief fields defined by its template.
- Run a representative synthetic brief through a versioned workflow and validate the deliverable against its output schema.
- Record review and feedback on a specific version. Apply a targeted revision and show its parent version, feedback and generation attempt.
- Present the reviewed text in the workspace and allow the creator to export it in a format suitable for the scenario.
