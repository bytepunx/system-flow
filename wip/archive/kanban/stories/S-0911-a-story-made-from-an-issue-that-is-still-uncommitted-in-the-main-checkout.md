---
id: S-0911
type: story
nature: improvement
title: A story made from an issue that is still uncommitted in the main checkout cannot close it with flai issue close --commit, since its worktree has no copy of the issue file
status: done
owner: alex
created: 2026-12-09T00:06:20Z
updated: 2026-12-09T16:06:48Z
transitions:
  - to: ready
    at: 2026-12-09T05:12:11Z
    by: alex
  - to: in-progress
    at: 2026-12-09T10:06:10Z
    by: agent-S-0911
  - to: review
    at: 2026-12-09T16:05:17Z
    by: agent-S-0911
  - to: done
    at: 2026-12-09T16:06:48Z
    by: orchestrator
tags: []
touches: [flai/cmd/branch.go, flai/internal/storygit/open.go, flai/internal/storygit/open_test.go, flai/cmd/stream_open_test.go, flai/internal/issues/stories.go, flai/internal/issues/stories_test.go, flai/cmd/issue.go, flai/cmd/issue_test.go, flai/internal/mcpserver/issues.go, flai/internal/mcpserver/issues_test.go, design/adrs/README.md, design/system/continuous-improvement.md, docs/users/flai.md, design/issues/I-0427-a-story-made-from-an-issue-that-is-still-uncommitted-in-the-main-checkout.md, design/issues/summary.md, design/adrs/0352-flai-story-start-and-flai-stream-open-commit-the-main-checkout-s-uncommitted.md, flai/internal/serve/container.go, flai/internal/storystart/start.go, design/system/flai-cli.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4449
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-09
      ceremony: 6
      work: 102
  models:
    - model: claude-opus-5-5
      input: 318
      output: 19266
      cache_read: 17493745
      cache_write: 619053
      cost: 6.1141
  strategic:
    - kind: planner
      seconds: 22
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 22
          output: 96
          cache_read: 1864010
          cache_write: 18986
          cost: 0.1288
        - model: claude-opus-5-5
          input: 115
          output: 7389
          cache_read: 7928907
          cache_write: 99355
          cost: 2.555
    - kind: orchestrator
      seconds: 113
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 29
          output: 300
          cache_read: 1134592
          cache_write: 136825
          cost: 0.4291
        - model: claude-sonnet-5-5
          input: 4
          output: 44
          cache_read: 14406
          cache_write: 30523
          cost: 0.0378
cost_of_delay:
  inputs:
    time_lost_per_cycle: 4m
    by: flai
    at: 2026-12-09T00:06:20Z
  value: 10
  by: planner-S-0911
  at: 2026-12-09T05:06:04Z
forecast:
  duration: 1h
  delivery: 2026-12-09T12:16:00Z
  basis: "Its own forecast of 1h; 5th in the pull order with an in-progress limit of 3, behind S-0901, S-0913, S-0920 and S-0914."
  by: flai
  at: 2026-12-09T10:05:54Z
finalized:
  by: alex
  at: 2026-12-09T05:11:57Z
---
# S-0911 A story made from an issue that is still uncommitted in the main checkout cannot close it with flai issue close --commit, since its worktree has no copy of the issue file

## Goal

This story remediates [I-0427](../../../design/issues/I-0427-a-story-made-from-an-issue-that-is-still-uncommitted-in-the-main-checkout.md), "A story made from an issue that is still uncommitted in the main checkout cannot close it with flai issue close --commit, since its worktree has no copy of the issue file". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0427 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0427 is closed with `flai issue close I-0427 --reason` saying what fixed it

## Tasks
- T-3844 Propose the fix for I-0427 from its instance and record it as an ADR
- T-3846 Commit on main the uncommitted issue a story remediates before its branch is cut
- T-3849 flai issue close and issue_close fall back to the main checkout's uncommitted issue a story's worktree lacks
- T-3851 Describe how a story closes an issue the main checkout held uncommitted
- T-3854 Close I-0427 with the fix that ended it

## Notes

Cost of delay inputs set by flai from I-0427. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.4 cycles of 168h (first reported 2026-11-29T07:50:53Z, 9.7 days before this story).

### Planning

Touches. The story declared none, and `flai touches suggest S-0911` lists nothing without a starting path, so every touch comes from the goal, I-0427's one instance (S-0858 and I-0426), D-0695, and the code layout:

- `flai/cmd/branch.go`, `flai/internal/storygit/open.go`, and their tests `flai/internal/storygit/open_test.go` and `flai/cmd/stream_open_test.go` (layout): where `flai story start` and `flai stream open` branch the story from main, the place a fix at the root, committing on main the uncommitted issue file the story remediates before the branch is cut, would go.
- `flai/internal/issues/stories.go` and `flai/internal/issues/stories_test.go` (layout): `StoriesMade`, `RepoFor`, and `Worktree` read which issues a story remediates and where its issues are read from.
- `flai/cmd/issue.go`, `flai/cmd/issue_test.go`, `flai/internal/mcpserver/issues.go`, and `flai/internal/mcpserver/issues_test.go` (layout): `flai issue close` and the MCP tool `issue_close`, which answered `I-0426 not found` in the worktree.
- `design/adrs/README.md` (design): the generated ADR index the decision's ADR changes; the ADR's own file has no name yet, and `flai task done` widens the touches to it.
- `design/system/continuous-improvement.md` § Cadence and `docs/users/flai.md` § From an analyzer's issue to a story and its MCP tools table (design): where recording and closing an issue from a story is described.
- The I-0427 file and `design/issues/summary.md` (goal): the second criterion closes I-0427.

No folder touch. No `after`: the story reads no other open story's output. S-0912, planned at the same time, is about a rebase that meets an issue file's close and main's remediation line; it shares the issue files' area but neither reads the other's output, and the trial merge judges any overlap.

Forecast. `flai forecast S-0911` gave 2m with no touches, and 32m once the 15 touches above were written (112 s per unit of size over 211 done improvement stories, size 17). Raised to 1h: the goal asks for a solution proposed and recorded before it is built, a step the size does not count. Delivery is flai's 07:51 moved by the 28m added.

Cost of delay. `flai cod S-0911` gave 10.00 USD a week from the operator's input, 4m lost per 168h cycle at 150 USD an hour. It stands: one occurrence, and D-0695 records a workaround that costs minutes, closing the issue in the main checkout without `--commit`.

### Accepted by the orchestrator

- Verified: c5ebbc01bb6148e670edcae2322833c6569e621e
- At: 2026-12-09T16:06:48Z

Verdict: pass
- 1: flai/internal/issues/stories.go, flai/internal/storygit/open.go, flai/cmd/branch.go, flai/internal/storystart/start.go, flai/internal/serve/container.go, flai/cmd/stream_open_test.go, flai/internal/storygit/open_test.go, flai/internal/issues/stories_test.go, design/adrs/0352-flai-story-start-and-flai-stream-open-commit-the-main-checkout-s-uncommitted.md
- 2: design/issues/I-0427-a-story-made-from-an-issue-that-is-still-uncommitted-in-the-main-checkout.md, design/issues/summary.md
