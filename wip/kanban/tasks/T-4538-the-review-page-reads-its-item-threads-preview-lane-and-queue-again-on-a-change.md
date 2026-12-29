---
id: T-4538
type: task
nature: improvement
title: The review page reads its item, threads, preview, lane, and queue again on a change to the story, its tasks, or its threads, debounced
status: done
parent: S-1066
owner: alex
created: 2026-12-24T17:22:59Z
updated: 2026-12-29T07:36:42Z
transitions:
  - to: ready
    at: 2026-12-29T07:28:19Z
    by: agent-S-1066
  - to: in-progress
    at: 2026-12-29T07:28:19Z
    by: agent-S-1066
  - to: done
    at: 2026-12-29T07:36:42Z
    by: agent-S-1066
stream: S-1066
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts]
usage:
  source: log
  seconds: 503
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 79
      output: 20735
      cache_read: 10539772
      cache_write: 124886
      cost: 3.404
  strategic:
    - kind: orchestrator
      seconds: 10
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 1
          cache_read: 35995
          cache_write: 999
          cost: 0.0397
---
# T-4538 The review page reads its item, threads, preview, lane, and queue again on a change to the story, its tasks, or its threads, debounced

## Work

Criteria 1 and 3. It waits for nothing.

- In `Review.svelte`, add a `change` listener for the story's item file, its tasks' files, and the files under `wip/threads/` that are on the story or one of its tasks. Use `changes.ts`'s `kindOf`, and tell a thread's story apart where the path does not say it.
- On each change, debounced, read again the item, its threads and their actions, the accept preview (`loadPreview`), and the lane and queue.
- On a kluster or checks event for the story, read the accept preview again too, in `klusterMoved`: such an event changes no file in the repository. In `review.ts`, `klusterWaiting` no longer tells the reader to reload the page.
- On a socket that reconnects, read everything again.
- A read that fails shows its error and keeps what the page showed.

## Done when

- Tests in `Review.svelte.test.ts` cover the success path: a change to the blocking thread reads the preview again and turns Accept on. A tick, a waiver, an edit, and a move each show with no reload. A story held only by its namespace has Accept turn on once a kluster or checks event brings a preview with no blocker. They also cover the failure paths:
  - a change for another story reads nothing
  - a burst of changes reads once
  - a failed read shows its error and keeps the page
  - a reconnect reads everything again
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045. The kluster and checks events were added by planner-S-1066, as TH-1671 approved.
