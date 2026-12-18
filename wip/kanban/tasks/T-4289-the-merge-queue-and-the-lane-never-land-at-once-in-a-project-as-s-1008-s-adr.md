---
id: T-4289
type: task
nature: feature
title: The merge queue and the lane never land at once in a project, as S-1008's ADR decides
status: backlog
parent: S-1012
owner: alex
created: 2026-12-18T00:20:03Z
updated: 2026-12-18T00:20:03Z
transitions: []
stream: S-1012
tags: [cli]
touches: [flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go]
after: [T-4286]
---
# T-4289 The merge queue and the lane never land at once in a project, as S-1008's ADR decides

## Work

- Do what S-1008's ADR decides for criterion 6. If it holds the queue off for a project whose workflow has a lane: `queuePass.look` in `flai/internal/serve/mergequeue.go` builds and lands no batch there, logs `merge queue not run` once with a reason of its own, as for `accept_reviews_off`, and `mergequeue.Compute` in `eligible.go` lists no story as eligible and says why, so that `flai queue`, `flai board`, and the dashboard say it. If the ADR runs the lane on the queue's code instead, with the batch size the lane's limit, write this task's work again from the ADR before starting, and widen its touches to `batch.go`, `land.go`, and `log.go`, which the story already declares.
- Once the acceptance leaves from the lane, `awaitsAcceptance` and `enteredReview` in `eligible.go` follow the lane. Check that nothing in the queue now reads a lane's story as one to enqueue.
- In `mergequeue_test.go` and `eligible_test.go`, show the queue does not run on the lane fixture, and runs as before on the baseline and on `flai/cmd/testdata/e2e-suites-board.md`.

This task waits for T-4286, whose `workflow.Lane` tells a project with a lane.

## Done when

- `flai test flai/internal/serve flai/internal/mergequeue` passes.
- The existing merge-queue tests pass unchanged.

## Notes
