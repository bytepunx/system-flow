---
id: S-1155
type: story
nature: improvement
title: Issues a story was made from stay uncommitted in the main checkout, so issue_close from the story's worktree cannot find them
status: backlog
owner: alex
created: 2027-01-02T08:59:13Z
updated: 2027-01-02T12:28:32Z
transitions: []
tags: [flai]
topics: [issues, git]
touches: [design/adrs/README.md, design/system/continuous-improvement.md, design/system/flai-cli.md, docs/users/flai.md, flai/internal/issues/stories.go, flai/internal/issues/stories_test.go, flai/cmd/stream_open_test.go, flai/internal/issues/merge.go, flai/internal/issues/merge_test.go, flai/internal/issues/generated.go, flai/internal/issues/generated_test.go, flai/cmd/stream_sync_test.go, flai/internal/issues/bring.go, flai/internal/issues/bring_test.go, flai/internal/mcpserver/issues.go, flai/internal/mcpserver/issues_test.go, flai/cmd/issue.go, flai/cmd/issue_test.go, docs/users/flai-reference.md, design/issues/I-0511-issues-a-story-was-made-from-stay-uncommitted-in-the-main-checkout-so-issue.md, design/issues/summary.md]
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
      seconds: 235
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 32
          output: 25529
          cache_read: 3618842
          cache_write: 299225
          cost: 3.6283
    - kind: orchestrator
      seconds: 102
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 24
          output: 206
          cache_read: 1487742
          cache_write: 132218
          cost: 2.0517
cost_of_delay:
  inputs:
    time_lost_per_cycle: 6m
    by: flai
    at: 2027-01-02T08:59:13Z
  value: 15
  by: planner-S-1155
  at: 2027-01-02T11:08:41Z
forecast:
  duration: 1h
  delivery: 2027-01-04T06:55:00Z
  basis: "Its own forecast of 1h; 34th in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151 and S-1154."
  by: flai
  at: 2027-01-02T12:28:32Z
finalized:
  by: orchestrator
  at: 2027-01-02T11:10:37Z
---
# S-1155 Issues a story was made from stay uncommitted in the main checkout, so issue_close from the story's worktree cannot find them

## Goal

This story remediates [I-0511](../../../design/issues/I-0511-issues-a-story-was-made-from-stay-uncommitted-in-the-main-checkout-so-issue.md), "Issues a story was made from stay uncommitted in the main checkout, so issue_close from the story's worktree cannot find them". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0511 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0511 is closed with `flai issue close I-0511 --reason` saying what fixed it

## Tasks
- T-5003 Two ADRs decide how a story's branch gets an issue main never committed and how a rebase merges an issue both sides added, and the design and the guide say the same
- T-5004 A story's start commits on main each uncommitted issue the story or one of its tasks names, whoever wrote the story
- T-5005 A rebase merges an issue file that main and the branch both added, in place of stopping for want of a base version
- T-5006 Closing an issue in a story's worktree takes the issue from the main checkout when main never committed it
- T-5007 I-0511 is closed with what fixed it

## Notes

Cost of delay inputs set by flai from I-0511. time_lost_per_cycle 6m: 5m per occurrence × 2 occurrences ÷ 1.8 cycles of 168h (first reported 2026-12-20T22:45:29Z, 12.4 days before this story).

### Planning

**Cause, read in the code and in S-1024's records.** ADR-0352 already commits the main checkout's uncommitted issues before a story's branch is cut. It did not run for S-1024, for this reason:

1. `CommitRemediated` in `flai/internal/issues/stories.go` takes only an issue whose `## Remediation` has the line naming the story as made from it. Only `flai issue story` and `issue_story` write that line.
2. S-1024 was written by hand and named I-0508 and I-0509 in its goal. Neither issue has the line, so both stayed untracked and the branch lacked them.
3. `issue_close` then said to run `flai stream sync`, which cannot bring a file main never committed.
4. The agent copied the files into the worktree. The acceptance committed main's copies, and the rebase stopped, since a file both sides added has no base version to merge from. The story was sent back (TH-1562).

**Solution.** Three parts:

- A start also commits an uncommitted, open issue that the story or one of its tasks names. This ends the case I-0511 reports.
- A rebase merges an issue file both sides added. I-0511's second instance proposes it, and the next part needs it.
- A close in the worktree takes the file from the main checkout when main never committed it. This covers an issue written after the branch was cut, and a start whose commit failed.

D-0781 has the agent close such an issue in the main checkout in place of copying it. That leaves the close off the branch, and `issue_close` closes in the story's worktree by default. This story ends the need for that advice.

**Left out.** `issue_bump` in a worktree keeps its refusal, since I-0511 does not report it. S-1150 covers a main checkout that has another branch checked out.

**Touches.** The story declared none.

- Issue: `flai/internal/issues/stories.go` and `merge.go`, from what its two instances describe, and the issue's own file.
- Design: `continuous-improvement.md` and `flai-cli.md` describe ADR-0352 and ADR-0126, which the two new ADRs refine. `design/adrs/README.md` is the index they are added to. Their own files have no number yet.
- Layout: `generated.go` reads a stop's versions. `flai/internal/mcpserver/issues.go` and `flai/cmd/issue.go` close an issue. `flai/internal/issues/bring.go` and its test are new. `flai/cmd/stream.go` holds the sync's help. The other test files are those of the changed code, with `flai/cmd/stream_open_test.go` and `flai/cmd/stream_sync_test.go`, which hold the tests of ADR-0352 and of the issue merge.
- Co-change, from `flai touches suggest` on these files: `docs/users/flai-reference.md`, which is generated from the help. It also lists the operators guide, the dashboard's documents, the conventions, and the template. They are left out: a search found none that describes these steps.
- Guide: `docs/users/flai.md` says when a start commits an issue and what a sync merges.
- Generated: `design/issues/summary.md`, which closing the issue rewrites.

**Tags and topics.** `flai` is the component the story changes. The topics are `issues` and `git`.

**Forecast.** flai gives 49m from 21 touches. It is raised to 1h: S-0911 and S-0912 built the two parts this story extends and took 74 and 107 minutes, on an earlier model. The delivery moves by the same 11 minutes.

**Cost of delay.** flai's 15 USD a week stands: 6 minutes lost per weekly cycle at 150 USD an hour. Both occurrences are from one story, which makes the figure high. The second also cost S-1024 a second close-out and review, which the issue's 5 minutes leave out, which makes it low.

**After.** None. S-1150 changes `stories.go` and its test too, but writes nothing this story reads.
