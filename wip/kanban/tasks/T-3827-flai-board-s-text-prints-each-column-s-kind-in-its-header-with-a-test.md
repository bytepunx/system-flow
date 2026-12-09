---
id: T-3827
type: task
nature: improvement
title: flai board's text prints each column's kind in its header, with a test
status: in-progress
parent: S-0907
owner: alex
created: 2026-12-09T05:04:50Z
updated: 2026-12-09T20:19:44Z
transitions:
  - to: ready
    at: 2026-12-09T20:19:44Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T20:19:44Z
    by: system-flow
stream: S-0907
tags: [flai]
touches: [flai/cmd/board.go, flai/cmd/board_test.go]
---
# T-3827 flai board's text prints each column's kind in its header, with a test

## Work

In `newBoardCmd` in `flai/cmd/board.go`, print each column's kind, `wf.Kind(st)`, in its header line, after the state's name and before its WIP count: `testing [active] (0/2)`, `done [accepted]`. Every column of the workflow gets it, the baseline's included. `--json` does not change.

Add a test to `flai/cmd/board_test.go` that reproduces I-0404: a project whose workflow file adds an active state `testing` with a WIP limit, where `flai board` prints `testing [active] (0/2)` and a baseline waiting state, such as `review`, prints its kind. It waits for no other task.

## Done when

- `flai board` prints every column's kind in its header line.
- The new test fails on the old print and passes on the new.
- `flai test flai/cmd/board.go flai/cmd/board_test.go` passes.

## Notes
