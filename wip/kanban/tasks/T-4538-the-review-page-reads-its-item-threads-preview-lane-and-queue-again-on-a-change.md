---
id: T-4538
type: task
nature: improvement
title: The review page reads its item, threads, preview, lane, and queue again on a change to the story, its tasks, or its threads, debounced
status: backlog
parent: S-1066
owner: alex
created: 2026-12-24T17:22:59Z
updated: 2026-12-24T17:22:59Z
transitions: []
stream: S-1066
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/events.ts, flaiover/src/lib/events.test.ts, flaiover/src/lib/changes.ts, flaiover/src/lib/changes.test.ts]
---
# T-4538 The review page reads its item, threads, preview, lane, and queue again on a change to the story, its tasks, or its threads, debounced

## Work

Criteria 1 and 3. It waits for nothing.

- In `Review.svelte`, add a `change` listener for the story's item file, its tasks' files, and the files under `wip/threads/` that are on the story or one of its tasks. Use `changes.ts`'s `kindOf`, and tell a thread's story apart where the path does not say it.
- On each change, debounced, read again the item, its threads and their actions, the accept preview (`loadPreview`), and the lane and queue.
- On a socket that reconnects, read everything again.
- A read that fails shows its error and keeps what the page showed.

## Done when

- Tests in `Review.svelte.test.ts` cover the success path: a change to the blocking thread reads the preview again and turns Accept on. A tick, a waiver, an edit, and a move each show with no reload. They also cover the failure paths:
  - a change for another story reads nothing
  - a burst of changes reads once
  - a failed read shows its error and keeps the page
  - a reconnect reads everything again
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
