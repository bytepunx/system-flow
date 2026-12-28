---
id: T-4532
type: task
nature: improvement
title: The review page shows each ticked criterion's evidence
status: done
parent: S-1064
owner: alex
created: 2026-12-24T17:21:41Z
updated: 2026-12-28T21:15:01Z
transitions:
  - to: ready
    at: 2026-12-28T20:31:36Z
    by: system-flow
  - to: in-progress
    at: 2026-12-28T20:31:37Z
    by: system-flow
  - to: done
    at: 2026-12-28T21:15:01Z
    by: agent-S-1064
stream: S-1064
tags: [dashboard]
touches: [flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts]
after: [T-4528]
usage:
  source: log
  seconds: 2604
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 224
      output: 25287
      cache_read: 4479510
      cache_write: 200923
      cost: 2.5256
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
