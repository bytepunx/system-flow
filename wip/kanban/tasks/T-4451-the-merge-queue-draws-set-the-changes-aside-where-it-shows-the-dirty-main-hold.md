---
id: T-4451
type: task
nature: improvement
title: The merge queue draws Set the changes aside where it shows the dirty-main hold
status: done
parent: S-1046
owner: alex
created: 2026-12-23T04:02:27Z
updated: 2026-12-25T03:12:54Z
transitions:
  - to: ready
    at: 2026-12-25T02:49:09Z
    by: agent-S-1046
  - to: in-progress
    at: 2026-12-25T02:49:09Z
    by: agent-S-1046
  - to: done
    at: 2026-12-25T03:12:54Z
    by: agent-S-1046
stream: S-1046
tags: [dashboard]
touches: [flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, design/components/flaiover/src/lib/components/MergeQueue.examples.json, flai/internal/hostapi/writes_spec.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/maincheckout.go, flai/internal/hostapi/maincheckout_test.go]
after: [T-4449, T-4450]
usage:
  source: log
  seconds: 1425
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 347
      output: 30281
      cache_read: 10224297
      cache_write: 299720
      cost: 4.5507
  strategic:
    - kind: orchestrator
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 8
          cache_read: 19034
          cache_write: 1106
          cost: 0.0076
---
# T-4451 The merge queue draws Set the changes aside where it shows the dirty-main hold

## Work

Criterion 3. It waits for T-4449, whose method the button runs.

- `MergeQueue.svelte`: where it shows a hold whose reason carries the action, draw it with S-1032's `Actions.svelte`, and show the stash's name after the run. S-1037 changes the same component's host action notice: sync first.

## Done when

- Tests in `MergeQueue.svelte.test.ts` find the button for a dirty-main hold, and the stash's name after the run.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
