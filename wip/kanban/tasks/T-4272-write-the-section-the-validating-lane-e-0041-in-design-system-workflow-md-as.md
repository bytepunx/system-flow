---
id: T-4272
type: task
nature: research
title: Write the section The validating lane (E-0041) in design/system/workflow.md as the ADR decided
status: backlog
parent: S-1008
owner: alex
created: 2026-12-17T23:51:11Z
updated: 2026-12-17T23:51:11Z
transitions: []
stream: S-1008
tags: [cli]
touches: [design/system/workflow.md]
after: [T-4270]
---
# T-4272 Write the section The validating lane (E-0041) in design/system/workflow.md as the ADR decided

## Work

This task waits for T-4270. It links the ADR that task names and numbers, and the operator's answers on that task's thread settle what this section says. It shares no path with T-4271, so the two run together once the thread is answered.

- Add `### The validating lane (E-0041)` under `## Transitions and who makes them`, after `### What waits on an acceptance (S-0296)`.
- Say what the ADR decided, from the operator's answers on the thread: the lane's place and kind, its limit, what approves a story into it, how it relates to the merge queue, which moves of main restart a validation, where a failed story goes, and what a project without the lane keeps. Link the ADR rather than repeat its reasoning.
- Say the lane is not built yet, and which story of E-0041 builds each part, as criterion 3 asks. Each line that names a story still in backlog or ready draws the advisory `docs.unstarted-story` (`documentation.md`'s project additions, ADR-0324). `--strict` passes over it, and the plan's thread asks the operator whether to keep the story list in the ADR alone.
- Bump the document's `updated`.
- Tick criterion 3 with `criteria_tick` once it is verified.

## Done when

- `design/system/workflow.md` has the section `### The validating lane (E-0041)`. It states the ADR's decisions, links the ADR, and names which story of E-0041 builds each part.
- Criterion 3 of S-1008 is ticked.
- `flai check --strict` and the markdown lint pass on `design/system/workflow.md`.

## Notes
