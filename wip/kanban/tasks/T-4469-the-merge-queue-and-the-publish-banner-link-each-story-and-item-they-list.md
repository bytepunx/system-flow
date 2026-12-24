---
id: T-4469
type: task
nature: improvement
title: The merge queue and the publish banner link each story and item they list
status: backlog
parent: S-1052
owner: alex
created: 2026-12-23T05:56:00Z
updated: 2026-12-23T05:56:00Z
transitions: []
stream: S-1052
tags: [dashboard]
touches: [flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts]
---
# T-4469 The merge queue and the publish banner link each story and item they list

## Work

Criteria 3, 4, and 7 for these two. It waits for nothing in this story; the story waits for S-1048's `IdLink`.

- `MergeQueue.svelte`: the stories in the batch, in each bisection step, in queue order, held back, and closing out. A joined list becomes one `IdLink` per story with the same separators.
- `PublishBanner.svelte`: the stories left out of any release and the items in each component's release plan.

## Done when

- Each component's test finds a link for a story in each list.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
