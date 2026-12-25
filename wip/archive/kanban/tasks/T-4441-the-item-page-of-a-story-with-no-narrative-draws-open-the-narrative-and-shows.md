---
id: T-4441
type: task
nature: improvement
title: The item page of a story with no narrative draws Open the narrative and shows it once open
status: done
parent: S-1043
owner: alex
created: 2026-12-23T04:01:09Z
updated: 2026-12-25T00:35:29Z
transitions:
  - to: ready
    at: 2026-12-25T00:16:34Z
    by: agent-S-1043
  - to: in-progress
    at: 2026-12-25T00:16:34Z
    by: agent-S-1043
  - to: done
    at: 2026-12-25T00:35:29Z
    by: agent-S-1043
stream: S-1043
tags: [dashboard]
touches: ["flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", flaiover/src/lib/actions.ts, flaiover/src/lib/actions.test.ts]
after: [T-4439]
usage:
  source: log
  seconds: 1135
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 108
      output: 28356
      cache_read: 6027456
      cache_write: 311945
      cost: 3.452
  strategic:
    - kind: orchestrator
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 5
          output: 52
          cache_read: 175894
          cache_write: 15726
          cost: 0.0724
---
# T-4441 The item page of a story with no narrative draws Open the narrative and shows it once open

## Work

Criterion 4. It waits for T-4439, whose method the button runs.

- `routes/items/[id]/+page.svelte`: for a story in progress or in review whose narrative is missing, draw **Open the narrative** with S-1032's `Actions.svelte`. Reload the narrative once the run passes.
- Build the action in `flaiover/src/lib/actions.ts` (ADR-0402 § 2).

## Done when

- Tests in `item.svelte.test.ts` find the button for a story with no narrative, none for one that has it, and the narrative after the run.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Work revised by planner-S-1043 as TH-1610 agreed: criterion number, and the action built in `flaiover/src/lib/actions.ts`.
