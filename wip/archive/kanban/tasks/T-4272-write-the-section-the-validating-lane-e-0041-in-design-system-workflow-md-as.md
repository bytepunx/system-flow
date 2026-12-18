---
id: T-4272
type: task
nature: research
title: Write the section The validating lane (E-0041) in design/system/workflow.md as the ADR decided
status: done
parent: S-1008
owner: alex
created: 2026-12-17T23:51:11Z
updated: 2026-12-18T17:24:59Z
transitions:
  - to: ready
    at: 2026-12-18T17:23:02Z
    by: agent-S-1008
  - to: in-progress
    at: 2026-12-18T17:23:02Z
    by: agent-S-1008
  - to: done
    at: 2026-12-18T17:24:59Z
    by: agent-S-1008
stream: S-1008
tags: [cli]
touches: [design/system/workflow.md]
after: [T-4270]
usage:
  source: log
  seconds: 117
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 23
      output: 8405
      cache_read: 1575077
      cache_write: 61783
      cost: 0.9168
  strategic:
    - kind: orchestrator
      seconds: 30
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 2
          cache_read: 36015
          cache_write: 2113
          cost: 0.014
---
# T-4272 Write the section The validating lane (E-0041) in design/system/workflow.md as the ADR decided

## Work

This task waits for T-4270. It links the ADR that task names and numbers, and the operator's answers on that task's thread settle what this section says. It shares no path with T-4271, so the two run together once the thread is answered.

- Add `### The validating lane (E-0041)` under `## Transitions and who makes them`, after `### What waits on an acceptance (S-0296)`.
- Say what the ADR decided, from the operator's answers on the thread: the lane's place and kind, its limit, what approves a story into it, how it relates to the merge queue, which moves of main restart a validation, where a failed story goes, and what a project without the lane keeps. Link the ADR rather than repeat its reasoning.
- Link the ADR's table of which story of E-0041 builds each part, as criterion 3 asks. Name no story of E-0041 and make no forward reference such as "not yet built" (`documentation.md`'s project additions, ADR-0324, TH-1541, D-0774).
- Bump the document's `updated`.
- Tick criterion 3 with `criteria_tick` once it is verified.

## Done when

- `design/system/workflow.md` has the section `### The validating lane (E-0041)`. It states the ADR's decisions, links the ADR and its table of which story of E-0041 builds each part, and names no story of E-0041.
- Criterion 3 of S-1008 is ticked.
- `flai check --strict` and the markdown lint pass on `design/system/workflow.md`.

## Notes
