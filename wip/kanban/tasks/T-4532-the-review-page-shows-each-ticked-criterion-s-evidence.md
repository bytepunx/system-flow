---
id: T-4532
type: task
nature: improvement
title: The review page shows each ticked criterion's evidence
status: backlog
parent: S-1064
owner: alex
created: 2026-12-24T17:21:41Z
updated: 2026-12-24T17:21:41Z
transitions: []
stream: S-1064
tags: [dashboard]
touches: [flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts]
after: [T-4528]
---
# T-4532 The review page shows each ticked criterion's evidence

## Work

Criterion 1, the dashboard. It waits for T-4528, whose block it reads from the item.

- In `flaiover/src/lib/review.ts`, read the evidence block beside `criteriaOf`.
- In `Review.svelte`, show under each ticked criterion its commit, files, and test, and mark one the operator ticked with no evidence.

## Done when

- Tests cover the success path: a criterion with evidence shows it. They also cover the failure paths:
  - a ticked criterion with no evidence shows as the operator's
  - an evidence entry for a criterion number the body lacks is not shown
  - an item with no block shows the criteria as today
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
