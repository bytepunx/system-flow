---
id: T-4444
type: task
nature: improvement
title: The charts page draws Measure usage, follows the run, and reloads the chart once it passes
status: done
parent: S-1044
owner: alex
created: 2026-12-23T04:01:32Z
updated: 2026-12-25T00:23:14Z
transitions:
  - to: ready
    at: 2026-12-25T00:18:19Z
    by: agent-S-1044
  - to: in-progress
    at: 2026-12-25T00:18:20Z
    by: agent-S-1044
  - to: done
    at: 2026-12-25T00:23:14Z
    by: agent-S-1044
stream: S-1044
tags: [dashboard]
touches: ["flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts"]
after: [T-4443]
usage:
  source: log
  seconds: 294
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 306
      output: 10997
      cache_read: 3475588
      cache_write: 129493
      cost: 1.7412
---
# T-4444 The charts page draws Measure usage, follows the run, and reloads the chart once it passes

## Work

Criterion 2. It waits for T-4443, whose method the button runs.

- `routes/charts/[kind]/+page.svelte` (about line 344): replace `flai serve agent usage --all --write` with S-1032's `Actions.svelte` and the method's action. Reload the chart's data when the run passes. S-1038 changes the same page for its upgrade notices and the forecast edit: sync first.

## Done when

- Tests in `charts.svelte.test.ts` find the button, its running state, and the reload after it passes.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
