---
id: T-4286
type: task
nature: feature
title: "The workflow reads the validating lane by its role: the limited waiting state the acceptance leaves from, its runs, and where a story is approved"
status: backlog
parent: S-1012
owner: alex
created: 2026-12-18T00:19:42Z
updated: 2026-12-18T18:08:09Z
transitions: []
stream: S-1012
tags: [cli]
touches: [flai/internal/workflow/lane.go, flai/internal/workflow/lane_test.go, flai/internal/workflow/testdata/validating-board.md, flai/internal/workflow/runs.go]
---
# T-4286 The workflow reads the validating lane by its role: the limited waiting state the acceptance leaves from, its runs, and where a story is approved

## Work

ADR-0394 choice 10: flai reads the lane by its role, never by the name `validating`. The lane is a state of the `waiting` kind with `limit: true` that the acceptance leaves from and that a transition from review enters.

- S-1011 writes `flai/internal/workflow/testdata/validating-board.md`. It has `validating` of the `waiting` kind with `limit: true` and `runs: {kluster: [deploy, checks]}`, the move from review, the send-backs, and the move back to review. Give `validating` a suite in its `runs` too, as ADR-0394 § Decision 1 does (`suites: [integration, smoke]`), if S-1011 left it out. Change nothing S-1011's tests read.
- Add `flai/internal/workflow/lane.go`. `Lane(item)` gives the lane, or none; the state stories wait in before it, where they are approved; and the transition between them. Build it on `AcceptFrom` and `SendBack` in `review.go`, and on the role helpers S-1011 adds there, never on a state's name. A workflow with no such state has no lane, and so does one whose state has no `limit: true`.
- If `StateRuns` in `runs.go` does not give the lane's own `runs` for a file with suite keys, make it.
- In `lane_test.go`, show the lane on the fixture. Show no lane on the baseline, on `e2e-board.md`, and on `flai/cmd/testdata/e2e-suites-board.md`, whose `integration` state has no `limit`.

This task waits for no other: the tasks after it read the lane through these helpers.

## Done when

- `flai test flai/internal/workflow` passes.
- The fixture loads with no finding of the workflow rules.
- The baseline and this repository's board have no lane, and `StateRuns` answers as before for each of their states.

## Notes
