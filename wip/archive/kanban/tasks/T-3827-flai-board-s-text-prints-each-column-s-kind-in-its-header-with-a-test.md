---
id: T-3827
type: task
nature: improvement
title: flai board's text prints each column's kind in its header, with a test
status: done
parent: S-0907
owner: alex
created: 2026-12-09T05:04:50Z
updated: 2026-12-09T20:25:43Z
transitions:
  - to: ready
    at: 2026-12-09T20:19:44Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T20:19:44Z
    by: system-flow
  - to: done
    at: 2026-12-09T20:25:42Z
    by: agent-S-0907
stream: S-0907
tags: [flai]
touches: [flai/cmd/board.go, flai/cmd/board_test.go, flai/cmd/commands_workflow_test.go, flai/cmd/workflow_e2e_test.go]
usage:
  source: log
  seconds: 358
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 11
      output: 1780
      cache_read: 1141767
      cache_write: 32665
      cost: 0.5253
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
