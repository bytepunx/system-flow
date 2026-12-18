---
id: T-4300
type: task
nature: feature
title: The review page shows whether a story is approved and its place in the lane's line or what holds it, and the cause and log of a send-back out of the lane
status: backlog
parent: S-1013
owner: alex
created: 2026-12-18T00:39:09Z
updated: 2026-12-18T00:39:09Z
transitions: []
stream: S-1013
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, design/components/flaiover/src/lib/components/MergeQueue.examples.json, "flaiover/src/routes/review/[id]/+page.svelte"]
after: [T-4298]
---
# T-4300 The review page shows whether a story is approved and its place in the lane's line or what holds it, and the cause and log of a send-back out of the lane

## Work

- `Review.svelte` already shows a story's holds, its place in the merge queue, and a send-back. It reads the queue's types from `MergeQueue.svelte`. For a project whose `board.get` carries `lane` (T-4298), show:
  - whether the story is approved, by whom and when, and its place in the lane's line, such as `2nd in line for validating`;
  - or what holds it, in flai's words;
  - for a story in the lane, the job's current step;
  - for a story sent back out of the lane, the cause, the step, the thread, and a link to the log. Read the log the way `resolve.status` and `log.read` already do for a state job (S-0814, ADR-0300).
- Put the types in `flaiover/src/lib/review.ts` beside the state job's. Reuse `MergeQueue.svelte`'s rows for the line where they fit, rather than drawing a second list. If `MergeQueue.svelte` changes, keep its examples file in step.
- Offer the approval itself on the page only as S-1008's ADR says it is made, through the host method S-1012 or the ADR names. If no method exists, show the state and leave the action out.
- With no lane, the page renders as today.
- In `Review.svelte.test.ts` and `review.test.ts`, show: an approved story in line, a held story, a story in the lane at a step, a story sent back with its cause and log, and the page unchanged with no lane.

This task waits for T-4298, whose `lane` key it reads.

## Done when

- `flai test` passes on the task's paths: `flaiover-lint`, `vitest`, `design-routes`, and `svelte-check`.
- The tests show the five cases.

## Notes
