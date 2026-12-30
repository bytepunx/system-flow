---
id: S-1111
type: story
nature: improvement
title: A rebase that applies cleanly can still leave two stories' identical imports duplicated, which only the close-out's svelte-check finds
status: backlog
owner: alex
created: 2026-12-30T15:05:26Z
updated: 2026-12-30T15:45:41Z
transitions: []
tags: [cli, git]
topics: [git, docs]
touches: [design/adrs/README.md, flai/internal/storygit/imports.go, flai/internal/storygit/imports_test.go, flai/internal/storygit/sync.go, flai/cmd/stream.go, flai/cmd/stream_sync.go, flai/cmd/stream_sync_test.go, docs/users/flai-reference.md, flai/internal/mergequeue/batch.go, flai/internal/mergequeue/batch_test.go, design/system/workflow.md, design/system/flai-cli.md, docs/users/flai.md, design/issues/I-0599-a-rebase-that-applies-cleanly-can-still-leave-two-stories-identical-imports.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 215
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 32
          output: 20181
          cache_read: 3173037
          cache_write: 270670
          cost: 3.2037
    - kind: orchestrator
      seconds: 17
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 16
          cache_read: 83757
          cache_write: 1544
          cost: 0.1082
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 20m
    by: flai
    at: 2026-12-30T15:05:26Z
  value: 50
  by: planner-S-1111
  at: 2026-12-30T15:41:23Z
forecast:
  duration: 1h
  delivery: 2026-12-31T18:12:00Z
  basis: "Its own forecast of 1h; 29th in the pull order with an in-progress limit of 2, behind S-1054, S-1091, S-1092, S-1103, S-1098, S-1101, S-1100, S-1099, S-1102, S-1096, S-0241, S-1014, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1104, S-1105, S-1106, S-1107, S-1108, S-1109 and S-1110."
  by: flai
  at: 2026-12-30T15:45:41Z
---
# S-1111 A rebase that applies cleanly can still leave two stories' identical imports duplicated, which only the close-out's svelte-check finds

## Goal

This story remediates [I-0599](../../../design/issues/I-0599-a-rebase-that-applies-cleanly-can-still-leave-two-stories-identical-imports.md), "A rebase that applies cleanly can still leave two stories' identical imports duplicated, which only the close-out's svelte-check finds". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0599 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0599 is closed with `flai issue close I-0599 --reason` saying what fixed it

## Tasks
- T-4783 An ADR and a sync step take a story's doubled import out after a clean rebase, with a test that reproduces I-0599
- T-4784 flai stream sync names each file it took a doubled import out of, in its report and its JSON
- T-4785 The merge queue's batch takes a doubled import out of each story it rebases
- T-4786 The design and the user guide say a rebase takes out a doubled import, and I-0599 is closed with what fixed it

## Notes

Cost of delay inputs set by flai from I-0599. time_lost_per_cycle 20m: 20m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T11:22:07Z, 0.2 days before this story; under one cycle counts as one).

### Planning

Proposed solution, to be confirmed on TH-1792 before T-4783 is built: after a rebase that ends clean, flai takes out the branch's copy of an import that main and the branch both added with the same text, and commits that on the branch, as ADR-0257 does for changelog lines.

The story declared no touches. Where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/storygit/sync.go` | Layout: holds the steps after a clean rebase |
| `flai/internal/storygit/imports.go`, `imports_test.go` | Layout: new files, since `sync.go` is near the 2,000-line limit |
| `flai/internal/mergequeue/batch.go`, `batch_test.go` | Layout and co-change: the batch rebases with its own code |
| `flai/cmd/stream.go`, `stream_sync.go`, `stream_sync_test.go` | Co-change and D-0592: the sync's JSON and report are written here |
| `docs/users/flai-reference.md` | Co-change: generated from the command's help |
| `design/system/workflow.md`, `design/system/flai-cli.md`, `docs/users/flai.md` | Design: describe what a rebase settles |
| `design/adrs/README.md` | Design: the index gains the new ADR, whose file has no name yet |
| The I-0599 file, `design/issues/summary.md` | Criterion 2: closing the issue writes both |

No touch is a folder. `flai/cmd/branch.go`, `flai/cmd/accept.go`, and `flai/internal/taskdone/taskdone.go`, which co-change lists, are left out: they call the shared rebase and print its result through code this story already changes.

- **Forecast, 1h:** raised from flai's 36m. S-0570, S-0702, and S-0857 each added a step to the same rebase, and took 51m, 55m, and 1h15m of agent time. The delivery moves by the same 24 minutes.
- **Cost of delay, 50 USD a week:** flai's figure, unchanged: 20m a cycle at 150 USD an hour, one cycle a week.
