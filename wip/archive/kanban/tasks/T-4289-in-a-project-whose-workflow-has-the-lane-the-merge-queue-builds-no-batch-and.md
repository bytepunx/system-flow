---
id: T-4289
type: task
nature: feature
title: In a project whose workflow has the lane, the merge queue builds no batch and its approvals and eligibility serve the lane, in approval order
status: done
parent: S-1012
owner: alex
created: 2026-12-18T00:20:03Z
updated: 2026-12-18T22:25:13Z
transitions:
  - to: ready
    at: 2026-12-18T21:42:26Z
    by: agent-S-1012
  - to: in-progress
    at: 2026-12-18T21:42:28Z
    by: agent-S-1012
  - to: done
    at: 2026-12-18T22:25:12Z
    by: agent-S-1012
stream: S-1012
tags: [cli]
touches: [flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/mergequeue/state.go, flai/internal/mergequeue/state_test.go, flai/cmd/verify.go, flai/internal/hostapi/reads.go, flai/internal/mergequeue/preflight.go, flai/internal/serve/autoresolve.go, flai/internal/serve/orchestrate_hold.go]
after: [T-4286]
usage:
  source: log
  seconds: 2564
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 359
      output: 62363
      cache_read: 10998469
      cache_write: 900543
      cost: 8.2373
---
# T-4289 In a project whose workflow has the lane, the merge queue builds no batch and its approvals and eligibility serve the lane, in approval order

## Work

ADR-0394 choice 5 (b) decides it: the lane runs on the state job and builds no batch, and it reuses the merge queue's approvals, eligibility, preflight, and dirty-main handling. An approval is the merge queue's enqueue (choice 3), kept in `.flai-cache/merge-queue/state.json` as `mergequeue.Enqueued`.

- `mergequeue.Batches` (`eligible.go`, about line 175) answers false for a project whose workflow has the lane (`workflow.Lane`, T-4286), whatever the `merge-queue` host action and `accept_reviews` say. `queuePass.look` in `flai/internal/serve/mergequeue.go` then builds and lands no batch, and logs `merge queue not run` once with a reason of its own, `lane`, as it logs `accept_reviews_off`.
- In such a project, the state a story is approved in is the one before the lane, review on the template. `awaitsAcceptance` and `enteredReview` in `eligible.go`, and `AddWith` in `state.go`, take a story there. Once S-1011 reads the acceptance's state by role, a story in review no longer awaits the acceptance, so without this `AddWith` refuses every approval. A story already in the lane is not offered for approval.
- Export one function that gives the approved stories in the lane's order, choice 9: first approved first, then entry into review, then ID, each with its `Entry` and its eligibility reasons. Today `enqueuedEligible` and `pick` in `batch.go` are unexported and `Queue.Eligible` is sorted by entry into review; build the new function in `eligible.go` or `state.go` and leave `batch.go` as it is.
- Export what the lane needs of the preflight and the dirty-main hold, if `MainPreflight` and `Preflight` in `preflight.go` are not enough. Widen this task's touches to the file you change.
- A project with no lane keeps every answer as today.
- In `eligible_test.go`, `state_test.go`, and `mergequeue_test.go`, on the lane fixture: no batch is built, an approval of a story in review is kept, the order is approval order with an ineligible story keeping its place, and `flai queue`'s reason names the lane. On the baseline and on `flai/cmd/testdata/e2e-suites-board.md`, the queue answers as before.

This task waits for T-4286, whose `workflow.Lane` tells a project with a lane.

## Done when

- `flai test flai/internal/serve flai/internal/mergequeue` passes.
- The existing merge queue tests pass unchanged.

## Notes
