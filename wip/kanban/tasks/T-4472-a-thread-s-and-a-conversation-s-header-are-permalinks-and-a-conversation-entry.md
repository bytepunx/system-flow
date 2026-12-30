---
id: T-4472
type: task
nature: improvement
title: A thread's and a conversation's header are permalinks, and a conversation entry links the story it was written from
status: done
parent: S-1053
owner: alex
created: 2026-12-23T05:56:14Z
updated: 2026-12-30T09:59:22Z
transitions:
  - to: ready
    at: 2026-12-30T09:49:49Z
    by: agent-S-1053
  - to: in-progress
    at: 2026-12-30T09:49:52Z
    by: agent-S-1053
  - to: done
    at: 2026-12-30T09:59:22Z
    by: agent-S-1053
stream: S-1053
tags: [dashboard]
touches: [flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, flaiover/src/lib/components/Messages.svelte, flaiover/src/lib/components/Messages.svelte.test.ts]
usage:
  source: log
  seconds: 570
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 129
      output: 8424
      cache_read: 3071929
      cache_write: 46249
      cost: 1.1069
    - model: claude-sonnet-5-6
      input: 45
      output: 24128
      cache_read: 1571036
      cache_write: 212247
      cost: 0.9291
  strategic:
    - kind: orchestrator
      seconds: 8
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 2
          output: 12
          cache_read: 64867
          cache_write: 18470
          cost: 0.1048
---
# T-4472 A thread's and a conversation's header are permalinks, and a conversation entry links the story it was written from

## Work

Criteria 1, 2, and 7 for threads and conversations. It waits for nothing in this story; the story waits for S-1048's `IdLink`.

- `Threads.svelte`: the thread's own ID in its header links to `/threads?thread=<id>`.
- `Messages.svelte`: the conversation's own ID in its header links to `/messages#<id>`, and each entry's story links to its item page.
- The title beside each ID goes through S-1049's `LogText`, so an ID it names, as in `Plan for E-0044`, links.
- When the thread a link names is not among the open ones, `Threads.svelte` turns **show resolved** on once and opens it. `Messages.svelte` does the same with **show closed** for the ID in the address, on load and when a link is followed on the page itself.

## Done when

- The tests find each permalink's href, an entry's story link, and a link for an ID in each title. A title with no ID reads as it did.
- Tests also cover a resolved thread and a closed conversation opened from their links, an ID that names none, which leaves the page on what it shows today, and a second read that fails, which keeps the open ones listed.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.

Added by planner-S-1053 on 2026-12-29, approved on TH-1735: the last item of Work and the second of Done when. Today `Threads.svelte` passes over a `select` that is not among the threads it loaded, and `Messages.svelte` follows the address's ID on its first load alone. The tests to extend are "opens on the thread a link names" and "opens on the first thread when the one a link names is not there" in `Threads.svelte.test.ts`, and "anchors each conversation by its ID" in `Messages.svelte.test.ts`.
