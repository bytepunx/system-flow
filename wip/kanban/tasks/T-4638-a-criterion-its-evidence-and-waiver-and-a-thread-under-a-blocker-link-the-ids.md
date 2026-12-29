---
id: T-4638
type: task
nature: improvement
title: A criterion, its evidence and waiver, and a thread under a blocker link the IDs they name
status: backlog
parent: S-1082
owner: agent
created: 2026-12-29T22:00:06Z
updated: 2026-12-29T22:00:06Z
transitions: []
stream: S-1082
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/CriterionWaiver.svelte, flaiover/src/lib/components/CriterionWaiver.svelte.test.ts]
after: [T-4637]
---
# T-4638 A criterion, its evidence and waiver, and a thread under a blocker link the IDs they name

## Work

Criteria 3, 4, and 7. It waits for the lane and blocker task, which changes the same page.

- A criterion's words and its evidence's test line go through `LogText`; the evidence's task is an `IdLink` in its code style.
- `CriterionWaiver.svelte` draws a waiver's reason and flai's refusal with `LogText`.
- A thread under a blocker: its title and last entry through `LogText`, and `on S-nnnn` or `on T-nnnn` through `IdLink`. An anchor that is a path stays text.

## Done when

- The tests find a link for an ID in a criterion, in an evidence line, in a waiver's reason, in a refused waiver, and in a thread's title, and the evidence task's and the thread's item links.
- A thread on a path draws the path as text.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
