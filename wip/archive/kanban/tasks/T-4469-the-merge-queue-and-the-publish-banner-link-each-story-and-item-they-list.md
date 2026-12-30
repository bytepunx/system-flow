---
id: T-4469
type: task
nature: improvement
title: The merge queue and the publish banner link each story and item they list
status: done
parent: S-1052
owner: alex
created: 2026-12-23T05:56:00Z
updated: 2026-12-30T10:52:34Z
transitions:
  - to: ready
    at: 2026-12-30T10:41:17Z
    by: agent-S-1052
  - to: in-progress
    at: 2026-12-30T10:41:17Z
    by: agent-S-1052
  - to: done
    at: 2026-12-30T10:52:34Z
    by: agent-S-1052
stream: S-1052
tags: [dashboard]
touches: [flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts]
after: [T-4467]
usage:
  source: log
  seconds: 677
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 197
      output: 21095
      cache_read: 3733346
      cache_write: 84153
      cost: 1.6984
  strategic:
    - kind: orchestrator
      seconds: 10
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 4
          output: 21
          cache_read: 159169
          cache_write: 18703
          cost: 0.2243
---
# T-4469 The merge queue and the publish banner link each story and item they list

## Work

Criteria 3, 4, and 7 for these two. The story also waits for S-1049's `LogText`. It waits for T-4467, since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732); the story waits for S-1048's `IdLink`.

- `MergeQueue.svelte`: the stories in the batch, in each bisection step, in queue order, held back, and closing out. A joined list becomes one `IdLink` per story with the same separators. So do the stories of the batch that fills, the story a batch fails with, and the story whose changes were set aside.
- flai's text in `MergeQueue.svelte` goes through `LogText`: why the queue is off or held, flai's refusal of a hold (`holdError`), a preflight finding, a batch's and a bisection step's summary, why a batch was dropped, and what a closing-out story waits for.
- `PublishBanner.svelte`: the stories left out of any release and the items in each component's release plan. Why a story is left out, and flai's refusal of a publish, go through `LogText`.

## Done when

- Each component's test finds a link for a story in each list, and for an ID in a failed batch's summary, a dropped batch's reason, a refused hold, a left-out story's reason, and a refused publish.
- Tests also cover a batch with no summary, and a text with no ID, which is drawn as it is.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.

Changed by planner-S-1052 on 2026-12-29, as approved on TH-1734: the refused hold, and the second item of Done when.
