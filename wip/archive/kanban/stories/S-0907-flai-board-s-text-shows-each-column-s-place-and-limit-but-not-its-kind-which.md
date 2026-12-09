---
id: S-0907
type: story
nature: improvement
title: flai board's text shows each column's place and limit but not its kind, which only --json and board.get give
status: done
owner: alex
created: 2026-12-09T00:06:17Z
updated: 2026-12-09T20:40:51Z
transitions:
  - to: ready
    at: 2026-12-09T05:09:06Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-09T20:18:24Z
    by: agent-S-0907
  - to: review
    at: 2026-12-09T20:39:41Z
    by: agent-S-0907
  - to: done
    at: 2026-12-09T20:40:51Z
    by: orchestrator
tags: [flai]
touches: [flai/cmd/board.go, flai/cmd/board_test.go, design/system/flai-cli.md, docs/users/flai.md, design/issues/I-0404-flai-board-s-text-shows-each-column-s-place-and-limit-but-not-its-kind-which.md, flai/cmd/commands_workflow_test.go, flai/cmd/workflow_e2e_test.go, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1284
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 3
      work: 38
  models:
    - model: claude-opus-5-5
      input: 90
      output: 14170
      cache_read: 9089597
      cache_write: 260042
      cost: 4.182
  strategic:
    - kind: planner
      seconds: 123
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 382
          output: 1387
          cache_read: 16032966
          cache_write: 1029757
          cost: 1.1671
        - model: claude-opus-5-5
          input: 700
          output: 15519
          cache_read: 36407837
          cache_write: 1858755
          cost: 11.5694
    - kind: orchestrator
      seconds: 143
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 39
          output: 330
          cache_read: 2078069
          cache_write: 124685
          cost: 0.7422
        - model: claude-sonnet-5-5
          input: 10
          output: 132
          cache_read: 103963
          cache_write: 31576
          cost: 0.1144
cost_of_delay:
  inputs:
    time_lost_per_cycle: 2m
    by: flai
    at: 2026-12-09T00:06:17Z
  value: 5
  by: planner-S-0907
  at: 2026-12-09T05:04:40Z
forecast:
  duration: 1h
  delivery: 2026-12-09T23:30:00Z
  basis: "Its own forecast of 1h; 2nd in the pull order with an in-progress limit of 2, behind S-0921, S-0923 and S-0922."
  by: flai
  at: 2026-12-09T18:21:17Z
finalized:
  by: orchestrator
  at: 2026-12-09T05:08:40Z
---
# S-0907 flai board's text shows each column's place and limit but not its kind, which only --json and board.get give

## Goal

This story remediates [I-0404](../../../design/issues/I-0404-flai-board-s-text-shows-each-column-s-place-and-limit-but-not-its-kind-which.md), "flai board's text shows each column's place and limit but not its kind, which only --json and board.get give". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0404 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0404 is closed with `flai issue close I-0404 --reason` saying what fixed it

## Tasks
- T-3827 flai board's text prints each column's kind in its header, with a test
- T-3828 Say in flai-cli.md and the users guide that flai board's text names each column's kind
- T-3829 Close I-0404 with the reason that flai board's text now names each column's kind

## Notes

Cost of delay inputs set by flai from I-0404. time_lost_per_cycle 2m: 5m per occurrence × 1 occurrence ÷ 3.1 cycles of 168h (first reported 2026-11-17T11:35:28Z, 21.5 days before this story).

### Planning

Proposed fix, from I-0404's one instance (S-0756's added state `testing` printed as `testing (0/2)`): `flai board`'s text prints each column's kind from the workflow (`wf.Kind(st)`, one of queue, active, waiting, accepted, cancelled) in its header line, after the state's name and before its WIP count, as `testing [active] (0/2)`, and `done [accepted]` for a column with no limit. Every column gets it, the baseline's included, since the issue says the gap is not particular to an added state. `--json` and `board.get` already carry `kind` and do not change.

Touches, all files, no folder:

| Touch | Source | Why |
|-------|--------|-----|
| `flai/cmd/board.go` | design, co-change | The header line is printed at `fmt.Fprintf(a.out, "%s%s\n", st, limit)` in `newBoardCmd`. |
| `flai/cmd/board_test.go` | co-change | Changed with `board.go` in S-0869; the test that reproduces I-0404 goes here. |
| `design/system/flai-cli.md` | co-change | Its `flai board` row says what the text prints. |
| `docs/users/flai.md` | co-change | Its `flai board` section says what the text prints. |
| `design/issues/I-0404-flai-board-s-text-shows-each-column-s-place-and-limit-but-not-its-kind-which.md` | criteria | Criterion 2 closes the issue with `flai issue close`. |

Left out: `flai/internal/context/reasons_figures.go`'s `boardText`, the orchestrator's copy of the board in its reason pack, which prints the same header; I-0404 names the plain `flai board` only. `flai/internal/workitem/boardview.go`, which co-changes with `board.go`, already carries the kind. `docs/users/flai-reference.md` is generated from flags, and no flag changes.

Figures:

- Forecast: `flai forecast` gave 2m from size 2 (2 criteria, 0 touches) at 48 s a unit. Raised to 1h: the story changes five files and runs a close-out, which took 14 to 31 minutes for S-0897 and S-0900 on 2026-12-09. Delivery 2026-12-09T08:00:00Z: seventh in the pull order behind six stories at an in-progress limit of 3, about two rounds of an hour each, then its own hour.
- Cost of delay value: 5.00 USD a week, as `flai cod` gives it from flai's input of 2m lost per 168h cycle at 150 USD an hour. It stands: the inputs are flai's from I-0404, and the impression costs little.

No `after`: the story reads no other story's output.

### Accepted by the orchestrator

- Verified: 910a57e788ee511998bcf9b7388483a74fa67edb
- At: 2026-12-09T20:40:51Z

Verdict: Accept. Both criteria are met and no convention breaks.
- 1: flai/cmd/board.go, flai/cmd/board_test.go, flai/cmd/commands_workflow_test.go, flai/cmd/workflow_e2e_test.go, design/system/flai-cli.md, docs/users/flai.md
- 2: design/issues/I-0404-flai-board-s-text-shows-each-column-s-place-and-limit-but-not-its-kind-which.md, design/issues/summary.md
