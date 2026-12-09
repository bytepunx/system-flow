---
id: S-0912
type: story
nature: improvement
title: A rebase cannot settle an issue file whose close on the branch meets the remediates line main wrote when it made the story, so the story's first sync after the close stops
status: done
owner: alex
created: 2026-12-09T00:06:21Z
updated: 2026-12-09T18:21:07Z
transitions:
  - to: ready
    at: 2026-12-09T05:12:11Z
    by: alex
  - to: in-progress
    at: 2026-12-09T16:33:31Z
    by: agent-S-0912
  - to: review
    at: 2026-12-09T18:20:00Z
    by: agent-S-0912
  - to: done
    at: 2026-12-09T18:21:07Z
    by: orchestrator
tags: [flai, sync, issues]
topics: [git, issues]
touches: [flai/internal/issues/merge.go, flai/internal/issues/merge_test.go, flai/cmd/stream_sync_test.go, design/adrs, design/adrs/README.md, design/system/continuous-improvement.md, design/system/flai-cli.md, docs/users/flai.md, design/issues/I-0433-a-rebase-cannot-settle-an-issue-file-whose-close-on-the-branch-meets-the.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 6406
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 8
      work: 170
  models:
    - model: claude-opus-5-5
      input: 2746
      output: 71505
      cache_read: 49842047
      cache_write: 873778
      cost: 16.9891
  strategic:
    - kind: planner
      seconds: 15
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 62
          output: 2990
          cache_read: 4855041
          cache_write: 46353
          cost: 1.4578
    - kind: orchestrator
      seconds: 80
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 25
          output: 226
          cache_read: 1030461
          cache_write: 140736
          cost: 0.3969
        - model: claude-sonnet-5-5
          input: 4
          output: 32
          cache_read: 14412
          cache_write: 16578
          cost: 0.0261
cost_of_delay:
  inputs:
    time_lost_per_cycle: 4m
    by: flai
    at: 2026-12-09T00:06:21Z
  value: 10
  by: planner-S-0912
  at: 2026-12-09T05:07:17Z
forecast:
  duration: 1h
  delivery: 2026-12-09T17:00:00Z
  basis: "Its own forecast of 1h; 2nd in the pull order with an in-progress limit of 3, behind S-0901, S-0911, S-0913 and S-0914."
  by: flai
  at: 2026-12-09T15:47:36Z
finalized:
  by: alex
  at: 2026-12-09T05:11:58Z
---
# S-0912 A rebase cannot settle an issue file whose close on the branch meets the remediates line main wrote when it made the story, so the story's first sync after the close stops

## Goal

This story remediates [I-0433](../../../design/issues/I-0433-a-rebase-cannot-settle-an-issue-file-whose-close-on-the-branch-meets-the.md), "A rebase cannot settle an issue file whose close on the branch meets the remediates line main wrote when it made the story, so the story's first sync after the close stops". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0433 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0433 is closed with `flai issue close I-0433 --reason` saying what fixed it

## Tasks
- T-3847 Reproduce I-0433 as failing tests of the issue merge and of a story's sync after it closes its issue
- T-3850 The issue merge merges the body around an issue's instances by sections, so a close on the branch meets main's remediates line without a stop
- T-3855 Record in an ADR, the design, and the user docs that the issue merge merges the body around the instances by sections
- T-3858 Close I-0433 with the reason naming the fix

## Notes

Cost of delay inputs set by flai from I-0433. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.4 cycles of 168h (first reported 2026-11-29T08:27:35Z, 9.7 days before this story).

### Planning

Proposed fix, from I-0433's one instance (S-0859 closing I-0425): `issues.Merge` in `flai/internal/issues/merge.go` takes the body before `## Instances` and the body after it (`head` and `tail`) whole, through `pick`, so a side that adds a line to `## Remediation` meets the other side's line there and the merge refuses with "the body after its Instances section". Main writes `Story S-nnnn remediates this issue, created from it at <ts>.` there when it makes the story (`LinkStory` in `flai/internal/issues/stories.go`); `issues.Close` on the branch appends `Closed <ts>: <reason>` and sets `status: closed` and `updated`. `status` changes on the branch alone and `updated` already takes the later side (ADR-0126), so, against what I-0433's instance says, `updated` does not stop it: the tail is the only part that does. The fix merges `head` and `tail`, when both sides changed them, with `storygit.MergeMarkdown` (ADR-0175, ADR-0276), which `issues` already imports: lines both sides add at one place come main's first, as the hand resolution of S-0859 put them. It still refuses what the section merge cannot settle. The trial merge already leaves out issue files, and the undone check I-0433 also names was retired by ADR-0339, so neither changes. T-3847 confirms first that the tail is the only part that stops today.

Layers: T-3847 (the failing tests); then T-3850 (the fix, which turns them green); then T-3855 (ADR and docs) and T-3858 (close I-0433) together, with no path in common.

Touches, and where each came from:

- `flai/internal/issues/merge.go`: design, ADR-0126's issue merge, the part that stops; `flai touches suggest` started from it.
- `flai/internal/issues/merge_test.go`: co-change, `flai touches suggest` from `merge.go` (2 of 3 commits, 67%).
- `flai/cmd/stream_sync_test.go`: layout, where the real-git sync tests of issue merges live (`testSyncMergesAnIssueBothSidesBumped`).
- `design/adrs`, `design/adrs/README.md`: layout, the ADR refining ADR-0126 and its generated index. `design/adrs` is kept as a folder touch: the new ADR's number and file name come from `flai adr new` only when T-3855 runs, so no task can name it yet.
- `design/system/continuous-improvement.md`, `design/system/flai-cli.md`, `docs/users/flai.md`: design, the "Merge" bullet, the `flai stream sync` row, and the "Issue files" bullet that say the rest of an issue's body comes from the side that changed it.
- `design/issues/I-0433-a-rebase-cannot-settle-an-issue-file-whose-close-on-the-branch-meets-the.md`, `design/issues/summary.md`: criterion 2, `flai issue close`, which writes the summary again.

Figures:

- Forecast 1h, raised from flai's 24m: S-0860, the nearest done story (the same issue merge, a reproduction first, an ADR, and the same documents), took 82m in progress and 4904 s of agent time for two fixes, and this story has one. Delivery 2026-12-09T09:00:00Z is flai's play-out of the pull order (08:20) moved by the 36m added, rounded.
- Cost of delay 10 USD a week stands as `flai cod` gives it: 4m lost per weekly cycle at 150 USD an hour, from the input flai set from I-0433.

No `after`: the story reads nothing another open story writes. S-0911 (closing an issue still uncommitted in the main checkout) and S-0916 (`issues.summary` at close-out) work near the same files, but this story builds on neither; a trial merge judges any overlap.

### Accepted by the orchestrator

- Verified: b6c500f896e2340dd7bf21f735a6896d8577a7b4
- At: 2026-12-09T18:21:07Z

Verdict: pass
- 1: flai/internal/issues/merge.go, flai/internal/issues/merge_test.go, flai/cmd/stream_sync_test.go, design/adrs/0356-an-issue-merge-merges-the-body-before-or-after-an-issue-s-instances-by-sections.md, design/adrs/README.md, design/system/continuous-improvement.md, design/system/flai-cli.md, docs/users/flai.md
- 2: design/issues/I-0433-a-rebase-cannot-settle-an-issue-file-whose-close-on-the-branch-meets-the.md, design/issues/summary.md
