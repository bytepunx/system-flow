---
id: S-1111
type: story
nature: improvement
title: A rebase that applies cleanly can still leave two stories' identical imports duplicated, which only the close-out's svelte-check finds
status: in-progress
owner: alex
created: 2026-12-30T15:05:26Z
updated: 2027-01-01T19:29:31Z
transitions:
  - to: ready
    at: 2027-01-01T15:48:26Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-01T19:29:31Z
    by: agent-S-1111
tags: [cli, git]
topics: [git, docs, template, conventions]
touches: [design/adrs/README.md, flai/internal/storygit/imports.go, flai/internal/storygit/imports_test.go, flai/internal/storygit/sync.go, flai/cmd/stream.go, flai/cmd/stream_sync.go, flai/cmd/stream_sync_test.go, docs/users/flai-reference.md, flai/internal/mergequeue/batch.go, flai/internal/mergequeue/batch_test.go, design/system/workflow.md, design/system/flai-cli.md, docs/users/flai.md, template/root/design/conventions/delegation.md, design/conventions/delegation.md, template/CHANGELOG.md, design/issues/I-0599-a-rebase-that-applies-cleanly-can-still-leave-two-stories-identical-imports.md, design/issues/summary.md]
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
      seconds: 366
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 60
          output: 36684
          cache_read: 4951778
          cache_write: 425391
          cost: 5.1274
    - kind: orchestrator
      seconds: 233
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 51
          output: 387
          cache_read: 2040791
          cache_write: 338563
          cost: 3.0468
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
  delivery: 2027-01-02T01:54:00Z
  basis: "Its own forecast of 1h; 4th in the pull order with an in-progress limit of 2, behind S-1144, S-1140, S-1141 and S-1143."
  by: flai
  at: 2027-01-01T19:29:13Z
finalized:
  by: orchestrator
  at: 2027-01-01T15:47:54Z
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

Solution: after a rebase that ends clean, flai takes out the branch's copy of an import that main and the branch both added with the same text, and commits that on the branch, as ADR-0257 does for changelog lines. Such a commit needs no new review. `flai serve` confirmed this on TH-1792 on 2027-01-01, after 48 hours with no answer from the operator.

The story declared no touches. Where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/storygit/sync.go` | Layout: holds the steps after a clean rebase |
| `flai/internal/storygit/imports.go`, `imports_test.go` | Layout: new files, since `sync.go` is near the 2,000-line limit |
| `flai/internal/mergequeue/batch.go`, `batch_test.go` | Layout and co-change: the batch rebases with its own code |
| `flai/cmd/stream.go`, `stream_sync.go`, `stream_sync_test.go` | Co-change and D-0592: the sync's JSON and report are written here |
| `docs/users/flai-reference.md` | Co-change: generated from the command's help |
| `design/system/workflow.md`, `design/system/flai-cli.md`, `docs/users/flai.md` | Design: describe what a rebase settles |
| `delegation.md` in `template/root/design/conventions/` and in `design/conventions/` | TH-1792: lists the changes a sync makes that need no new review |
| `template/CHANGELOG.md` | TH-1792: a changed baseline rule gets a line there |
| `design/adrs/README.md` | Design: the index gains the new ADR, whose file has no name yet |
| The I-0599 file, `design/issues/summary.md` | Criterion 2: closing the issue writes both |

No touch is a folder. `flai/cmd/branch.go`, `flai/cmd/accept.go`, and `flai/internal/taskdone/taskdone.go`, which co-change lists, are left out: they call the shared rebase and print its result through code this story already changes. `flai/internal/harness/harness.go` is left out too: the prompt it gives the story's agent mentions files flai writes itself in general, and leaves the list to the convention.

- **Forecast, 1h:** raised from flai's 43m. S-0570, S-0702, and S-0857 each added a step to the same rebase, and took 51m, 55m, and 1h15m of agent time. The convention adds one sentence in two files and a changelog line, which the hour holds. The delivery moves by the same 17 minutes.
- **Cost of delay, 50 USD a week:** flai's figure, unchanged: 20m a cycle at 150 USD an hour, one cycle a week.
