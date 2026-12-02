---
id: S-0865
type: story
nature: remediation
title: flai stream sync reports a rebased branch undoes main's line when both extend the same one-line list in system-flow.yaml and the branch keeps every entry of main's
status: done
owner: alex
created: 2026-12-02T19:26:11Z
updated: 2026-12-02T20:51:40Z
transitions:
  - to: ready
    at: 2026-12-02T19:29:19Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-02T19:29:25Z
    by: agent-S-0865
  - to: review
    at: 2026-12-02T20:50:31Z
    by: agent-S-0865
  - to: done
    at: 2026-12-02T20:51:40Z
    by: orchestrator
blocked:
  - from: 2026-12-02T20:34:06Z
    until: 2026-12-02T20:34:42Z
    reason: awaiting the operator on TH-1354
tags: [flai, sync]
topics: [git]
touches: [flai/internal/storygit/undone.go, flai/internal/storygit/undone_test.go, flai/internal/storygit/sync_test.go, design/adrs, design/adrs/README.md, design/system/workflow.md, design/system/flai-cli.md, docs/users/flai.md, design/issues/I-0437-flai-stream-sync-reports-a-rebased-branch-undoes-main-s-line-when-both-extend.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4832
  priced_by: harness
  turns:
    - day: 2026-12-02
      ceremony: 3
      work: 74
  models:
    - model: claude-opus-5-5
      input: 264
      output: 60437
      cache_read: 24624871
      cache_write: 898369
      cost: 11.5574
  strategic:
    - kind: planner
      seconds: 165
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 60
          output: 155
          cache_read: 3101173
          cache_write: 178293
          cost: 0.2241
        - model: claude-opus-5-5
          input: 76
          output: 18728
          cache_read: 4528273
          cache_write: 287093
          cost: 2.7342
    - kind: orchestrator
      seconds: 131
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 68
          output: 538
          cache_read: 2122032
          cache_write: 329943
          cost: 0.7983
        - model: claude-sonnet-5-5
          input: 8
          output: 68
          cache_read: 73851
          cache_write: 35869
          cost: 0.0908
cost_of_delay:
  inputs:
    time_lost_per_cycle: 20m
    by: flai
    at: 2026-12-02T19:26:11Z
  value: 50
  by: planner-S-0865
  at: 2026-12-02T19:28:35Z
forecast:
  duration: 1h
  delivery: 2026-12-02T20:40:00Z
  basis: "flai forecast's 33m (160 s per unit over 74 medium remediation stories, size 12) raised to 1h: S-0767 and S-0800, single fixes of the same undone check with an ADR, took 48m and 57m in progress, and this story adds a reproduction first"
  by: planner-S-0865
  at: 2026-12-02T19:28:35Z
finalized:
  by: orchestrator
  at: 2026-12-02T19:29:01Z
---
# S-0865 flai stream sync reports a rebased branch undoes main's line when both extend the same one-line list in system-flow.yaml and the branch keeps every entry of main's

## Goal

This story remediates [I-0437](../../../design/issues/I-0437-flai-stream-sync-reports-a-rebased-branch-undoes-main-s-line-when-both-extend.md), "flai stream sync reports a rebased branch undoes main's line when both extend the same one-line list in system-flow.yaml and the branch keeps every entry of main's". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0437 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0437 is closed with `flai issue close I-0437 --reason` saying what fixed it

## Tasks
- T-3688 Reproduce I-0437 as failing tests of the undone check on a one-line YAML list
- T-3689 The undone check keeps main's one-line YAML or JSON list that the branch's list on the same key extends
- T-3690 Record the undone check's rule for a one-line YAML or JSON list in an ADR and the documents that state ADR-0297
- T-3691 Close I-0437 with the reason naming the fix

## Notes

Cost of delay inputs set by flai from I-0437. time_lost_per_cycle 20m carried over from I-0437's Impact section. Its Impact time_lost_per_cycle was taken rather than the 20m derived from its cost and count.

### Planning

Proposed fix, from I-0437's instance (authstar S-0065, `tests[0].paths` in `system-flow.yaml`): the undone check's `notKept` in `flai/internal/storygit/undone.go`, which `FindUndone` uses at sync and `RecordedUndone` at accept and in the merge queue, keeps main's line in a YAML or JSON file (`.yaml`, `.yml`, `.json`) when it is a flow sequence on one line, a key and `[` ... `]`, and a line the branch adds has the same text before its `[`, so it is not commented out, and its sequence holds every element of main's, compared trimmed and unquoted, as a multiset in any order. Each added line keeps one of main's lines at most, and an added line that is one of main's removed lines keeps none, so a replayed revert is still caught, as ADR-0297 and ADR-0336 hold. Every other line of a non-markdown file keeps the position compare of ADR-0309. This general rule is chosen over a manifest-only compare by parsed value: it covers `system-flow.yaml` and every other YAML or JSON list written on one line, it stays a line rule like the others, and it needs no YAML parser in `storygit`.

Touches, and where each came from:

- `flai/internal/storygit/undone.go`, `flai/internal/storygit/undone_test.go`: design, the undone check of ADR-0155, ADR-0297, and ADR-0309, which I-0437 names.
- `flai/internal/storygit/sync_test.go`: co-change, `flai touches suggest` from the two files above (3 of 10 commits); its `TestSyncFindsNothingUndoneWhenAResolvedStop…` tests are where the sync reproduction goes. `flai/internal/storygit/sync.go` (3 of 10) is left out: the rule needs only the path, which `notKept` already has. `flai/cmd/stream_sync_test.go`, `flai/internal/hostapi/reads_test.go`, and `flai/internal/mergequeue/eligible_test.go` (2 of 10 each) are left out: they read the record, whose shape does not change.
- `design/adrs/`, `design/adrs/README.md`: layout, the new ADR and its generated index. `design/adrs/` is kept as a folder touch: the new ADR's number and file name come from `flai adr new` only when its task runs, so no task can name it yet.
- `design/system/workflow.md`, `design/system/flai-cli.md`, `docs/users/flai.md`: design, the paragraph on S-0371's undone check, the `flai stream sync` row, and the bullet "Main's change undone", each of which states the markdown-only rule of ADR-0297.
- `design/issues/I-0437-flai-stream-sync-reports-a-rebased-branch-undoes-main-s-line-when-both-extend.md`, `design/issues/summary.md`: criterion 2, `flai issue close`.

Figures:

- Forecast 1h, raised from flai's 33m (160 s per unit over 74 medium remediation stories, size 12): S-0767 and S-0800, single fixes of the same undone check with an ADR, took 48m and 57m in progress, and this story adds a reproduction first. Delivery moved by the same 27m, to 2026-12-02T20:40:00Z.
- Cost of delay 50 USD a week stands as `flai cod` gives it: 20m lost per weekly cycle at 150 USD an hour, from the input carried from I-0437.

No `after`: the story reads nothing another open story writes.

### Accepted by the orchestrator

- Verified: 4412ac853520c561e68a35f3117743a922a49ef1
- At: 2026-12-02T20:51:40Z

Verdict: pass at 4412ac853520c561e68a35f3117743a922a49ef1
- 1: flai/internal/storygit/undone.go, flai/internal/storygit/undone_test.go, flai/internal/storygit/sync_test.go, design/adrs/0337-a-one-line-yaml-or-json-flow-list-of-main-s-that-a-rebased-branch-removes-is.md, design/system/flai-cli.md, design/system/workflow.md, docs/users/flai.md
- 2: design/issues/I-0437-flai-stream-sync-reports-a-rebased-branch-undoes-main-s-line-when-both-extend.md, design/issues/summary.md
