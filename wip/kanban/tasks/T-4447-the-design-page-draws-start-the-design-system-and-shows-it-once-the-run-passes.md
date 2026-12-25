---
id: T-4447
type: task
nature: improvement
title: The design page draws Start the design system and shows it once the run passes
status: done
parent: S-1045
owner: alex
created: 2026-12-23T04:01:54Z
updated: 2026-12-25T01:58:34Z
transitions:
  - to: ready
    at: 2026-12-25T01:54:34Z
    by: agent-S-1045
  - to: in-progress
    at: 2026-12-25T01:54:35Z
    by: agent-S-1045
  - to: done
    at: 2026-12-25T01:58:34Z
    by: agent-S-1045
stream: S-1045
tags: [dashboard]
touches: [flaiover/src/routes/design/+page.svelte, flaiover/src/routes/design/design.svelte.test.ts]
after: [T-4446]
usage:
  source: log
  seconds: 239
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 163
      output: 8532
      cache_read: 2465220
      cache_write: 78786
      cost: 1.1626
  strategic:
    - kind: orchestrator
      seconds: 5
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 6
          cache_read: 19239
          cache_write: 783
          cost: 0.0075
---
# T-4447 The design page draws Start the design system and shows it once the run passes

## Work

Criterion 2. It waits for T-4446, whose method the button runs.

- `routes/design/+page.svelte` (about line 456): replace `flai design init` with S-1032's `Actions.svelte` and the method's action. Reload the page's data when the run passes. S-1038 changes the same page's upgrade notices: sync first.

## Done when

- Tests in `design.svelte.test.ts` find the button for a project with no design system, and the design system after the run.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
