---
id: T-4472
type: task
nature: improvement
title: A thread's and a conversation's header are permalinks, and a conversation entry links the story it was written from
status: backlog
parent: S-1053
owner: alex
created: 2026-12-23T05:56:14Z
updated: 2026-12-23T05:56:14Z
transitions: []
stream: S-1053
tags: [dashboard]
touches: [flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, flaiover/src/lib/components/Messages.svelte, flaiover/src/lib/components/Messages.svelte.test.ts]
---
# T-4472 A thread's and a conversation's header are permalinks, and a conversation entry links the story it was written from

## Work

Criteria 1, 2, and 7 for threads and conversations. It waits for nothing in this story; the story waits for S-1048's `IdLink`.

- `Threads.svelte`: the thread's own ID in its header links to `/threads?thread=<id>`.
- `Messages.svelte`: the conversation's own ID in its header links to `/messages#<id>`, and each entry's story links to its item page.

## Done when

- The tests find each permalink's href and an entry's story link.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
