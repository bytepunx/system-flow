---
id: S-0860
type: story
nature: improvement
title: flai stream sync flags a rebased issue bump as undoing main's change, because the issue's count line changes on both sides
status: done
owner: alex
created: 2026-11-29T07:53:25Z
updated: 2026-11-29T09:48:17Z
transitions:
  - to: ready
    at: 2026-11-29T08:01:59Z
    by: orchestrator
  - to: in-progress
    at: 2026-11-29T08:25:20Z
    by: agent-S-0860
  - to: review
    at: 2026-11-29T09:46:50Z
    by: agent-S-0860
  - to: done
    at: 2026-11-29T09:48:17Z
    by: orchestrator
tags: [flai, sync, issues]
topics: [git, issues]
touches: [flai/internal/issues/merge.go, flai/internal/issues/merge_test.go, flai/internal/storygit/undone.go, flai/internal/storygit/undone_test.go, flai/internal/storygit/sync_test.go, flai/cmd/stream_sync_test.go, design/adrs, design/adrs/README.md, design/system/workflow.md, design/system/continuous-improvement.md, docs/users/flai.md, design/issues/I-0428-flai-stream-sync-flags-a-rebased-issue-bump-as-undoing-main-s-change-because.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4904
  priced_by: harness
  turns:
    - day: 2026-11-29
      ceremony: 1
      test_runs: 2
      work: 44
  models:
    - model: claude-opus-5-5
      input: 298
      output: 101516
      cache_read: 18900244
      cache_write: 1144240
      cost: 12.4664
  strategic:
    - kind: planner
      seconds: 223
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 66
          output: 21047
          cache_read: 2534966
          cache_write: 91072
          cost: 1.6568
    - kind: orchestrator
      seconds: 151
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 56
          output: 503
          cache_read: 1943739
          cache_write: 267097
          cost: 0.7155
        - model: claude-sonnet-5-5
          input: 8
          output: 68
          cache_read: 75935
          cache_write: 38245
          cost: 0.0943
cost_of_delay:
  inputs:
    time_lost_per_cycle: 16m
    by: flai
    at: 2026-11-29T07:53:25Z
  value: 40
  by: planner-S-0860
  at: 2026-11-29T08:00:44Z
forecast:
  duration: 1h30m
  delivery: 2026-11-29T10:08:00Z
  basis: "flai forecast's 30m (112 s per unit over 196 large improvement stories, size 16) raised to 1h30m: S-0767 and S-0800, single fixes of the same undone check with an ADR, took 48m and 57m in progress, and this story has two fixes and a reproduction first"
  by: planner-S-0860
  at: 2026-11-29T08:00:44Z
finalized:
  by: orchestrator
  at: 2026-11-29T08:01:32Z
---
# S-0860 flai stream sync flags a rebased issue bump as undoing main's change, because the issue's count line changes on both sides

## Goal

This story remediates [I-0428](../../../design/issues/I-0428-flai-stream-sync-flags-a-rebased-issue-bump-as-undoing-main-s-change-because.md), "flai stream sync flags a rebased issue bump as undoing main's change, because the issue's count line changes on both sides". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0428 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0428 is closed with `flai issue close I-0428 --reason` saying what fixed it

## Tasks
- T-3669 Reproduce I-0428's three authstar instances as failing tests of the issue merge and the undone check
- T-3670 The issue merge takes the earlier first_reported of the two sides and keeps the count its instances reproduce
- T-3671 The undone check passes over an issue file's count, cost, first_reported, last_reported, and updated lines that the branch replaces
- T-3672 Record the issue merge's first_reported and the undone check's issue tally lines in an ADR, the design, and the user docs
- T-3673 Close I-0428 with the reason naming the fix

## Notes

Cost of delay inputs set by flai from I-0428. time_lost_per_cycle 16m carried over from I-0428's Impact section. Its Impact time_lost_per_cycle was taken rather than the 8m derived from its cost and count.

### Planning

Proposed fix, from I-0428's instances: the undone check (`notKept` in `flai/internal/storygit/undone.go`, used by `FindUndone` at sync and `RecordedUndone` at accept and in the merge queue) passes over an issue file's front matter lines `count`, `cost`, `first_reported`, `last_reported`, and `updated` that the branch replaces with a line of the same key, since the issue merge of ADR-0126 recomputes them; and `issues.Merge` takes the earlier `first_reported` of two sides instead of stopping. The count is not recounted from instance blocks, since an issue's count may exceed them; T-3669 shows whether `mergedTally` is wrong at all on today's flai.

Touches, and where each came from:

- `flai/internal/issues/merge.go`, `flai/internal/issues/merge_test.go`: design, ADR-0126's issue merge, which I-0428 names.
- `flai/internal/storygit/undone.go`, `flai/internal/storygit/undone_test.go`: design, the undone check of ADR-0155, ADR-0297, and ADR-0309.
- `flai/internal/storygit/sync.go`, `flai/internal/storygit/sync_test.go`: co-change, `flai touches suggest` from the two code files (3 and 2 of 9 commits); `sync.go` holds `SyncOptions`, which may carry the issue-path match.
- `flai/cmd/stream_sync_test.go`: layout, where the sync's issue-merge test lives (`TestSyncFilesMergeTheIssueFilesAndGenerateTheADRIndex`).
- `design/adrs/`, `design/adrs/README.md`: layout, the new ADR and its generated index. `design/adrs/` is kept as a folder touch: the new ADR's number and file name come from `flai adr new` only when T-3672 runs.
- `design/system/workflow.md`, `design/system/continuous-improvement.md`, `docs/users/flai.md`: design, the paragraphs and bullet that describe the undone check and the issue merge.
- `design/issues/I-0428-flai-stream-sync-flags-a-rebased-issue-bump-as-undoing-main-s-change-because.md`, `design/issues/summary.md`: criterion 2, `flai issue close`.

Figures:

- Forecast 1h30m, raised from flai's 30m: S-0767 and S-0800, single fixes of the same undone check with an ADR, took 48m and 57m in progress, and this story has two fixes and a reproduction first. Delivery moved by the same hour.
- Cost of delay 40 USD a week stands as `flai cod` gives it: 16m lost per weekly cycle at 150 USD an hour, from the operator's input carried from I-0428.

No `after`: the story reads nothing another open story writes.

### Accepted by the orchestrator

- Verified: c7a89a170b2b6f90d6f09127819fdaa72d0c151e
- At: 2026-11-29T09:48:17Z

Verdict: pass. Both criteria are met at c7a89a1 with the close-out green and no convention breach.
- 1: flai/internal/issues/merge.go, flai/internal/issues/merge_test.go, flai/internal/storygit/undone.go, flai/internal/storygit/undone_test.go, flai/internal/storygit/sync_test.go, flai/cmd/stream_sync_test.go
- 2: design/issues/I-0428-flai-stream-sync-flags-a-rebased-issue-bump-as-undoing-main-s-change-because.md, design/issues/summary.md
