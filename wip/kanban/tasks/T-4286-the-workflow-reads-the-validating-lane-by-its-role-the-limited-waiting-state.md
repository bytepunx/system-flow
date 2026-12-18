---
id: T-4286
type: task
nature: feature
title: "The workflow reads the validating lane by its role: the limited waiting state the acceptance leaves from, its runs, and where a story is approved"
status: backlog
parent: S-1012
owner: alex
created: 2026-12-18T00:19:42Z
updated: 2026-12-18T00:19:42Z
transitions: []
stream: S-1012
tags: [cli]
touches: [flai/internal/workflow/lane.go, flai/internal/workflow/lane_test.go, flai/internal/workflow/testdata/validating-board.md, flai/internal/workflow/runs.go]
---
# T-4286 The workflow reads the validating lane by its role: the limited waiting state the acceptance leaves from, its runs, and where a story is approved

## Work

- Read S-1008's ADR for the lane's shape: its name, its kind, where a story is approved (the move into the lane, or a mark or a `queue`-kind state in review), and the order it takes stories in.
- In `flai/internal/workflow/testdata/validating-board.md`, which S-1011 wrote, give `validating` `limit: true`, its `runs` (a suite and the cluster's steps), and the `send-back` transition out of it, if S-1011 left any of them out. Change nothing S-1011's tests read.
- Add `flai/internal/workflow/lane.go`: `Lane(item)` gives the lane, the state of the `waiting` kind with `limit: true` that the transition with the `accept` effect leaves from, or none; the state stories wait in before it; and the transition between them. Read every state by its role through `AcceptFrom` and `SendBack` in `review.go`, never by its name. A workflow with no such state has no lane.
- If `StateRuns` in `runs.go` does not give the lane's own `runs` for a file with suite keys, make it.
- In `lane_test.go`, show the lane on the fixture, no lane on the baseline and on `e2e-board.md`, and none on `flai/cmd/testdata/e2e-suites-board.md`, whose `integration` state has no `limit`.

This task waits for no other: the tasks after it read the lane through these helpers.

## Done when

- `flai test flai/internal/workflow` passes.
- The fixture loads with no finding of the workflow rules.
- The baseline and this repository's board have no lane, and `StateRuns` answers as before for each of their states.

## Notes
