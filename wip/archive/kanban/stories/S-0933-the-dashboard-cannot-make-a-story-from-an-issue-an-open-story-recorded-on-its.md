---
id: S-0933
type: story
nature: improvement
title: The dashboard cannot make a story from an issue an open story recorded on its branch, because flai issue story --story leaves its Remediation edit uncommitted in that story's worktree
status: done
owner: alex
created: 2026-12-11T04:44:23Z
updated: 2026-12-11T07:53:40Z
transitions:
  - to: ready
    at: 2026-12-11T05:03:28Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-11T06:40:57Z
    by: agent-S-0933
  - to: review
    at: 2026-12-11T07:50:19Z
    by: agent-S-0933
  - to: done
    at: 2026-12-11T07:53:40Z
    by: orchestrator
tags: [flai, flaiover]
topics: [issues, dashboard]
touches: [flai/cmd/issue.go, flai/cmd/storycommit.go, flai/cmd/issue_test.go, flai/internal/mcpserver/issues.go, flai/internal/mcpserver/issues_test.go, flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_test.go, "flaiover/src/routes/api/issues/[id]/story/+server.ts", flaiover/src/routes/api/issues/issues.test.ts, flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts, docs/users/flai.md, docs/users/flai-reference.md, docs/users/flaiover.md, design/system/continuous-improvement.md, design/system/flaiover-dashboard.md, design/system/flai-cli.md, flai/internal/storygit/commit.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, design/issues/I-0456-the-dashboard-cannot-make-a-story-from-an-issue-an-open-story-recorded-on-its.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4167
  priced_by: harness
  turns:
    - day: 2026-12-11
      hand_edits: 2
      work: 89
  models:
    - model: claude-opus-5-5
      input: 14580
      output: 61784
      cache_read: 18295375
      cache_write: 567780
      cost: 9.4807
  strategic:
    - kind: planner
      seconds: 315
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 78
          output: 30540
          cache_read: 4209742
          cache_write: 183946
          cost: 0.3018
        - model: claude-opus-5-5
          input: 122
          output: 18543
          cache_read: 10289187
          cache_write: 168891
          cost: 4.1327
    - kind: orchestrator
      seconds: 249
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 42
          output: 290
          cache_read: 1364963
          cache_write: 367485
          cost: 0.5982
        - model: claude-sonnet-5-5
          input: 20
          output: 199
          cache_read: 186639
          cache_write: 109780
          cost: 0.2498
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-11T04:44:23Z
  value: 25
  by: planner-S-0933
  at: 2026-12-11T05:01:51Z
forecast:
  duration: 2h
  delivery: 2026-12-11T09:31:00Z
  basis: "Its own forecast of 2h; 1st in the pull order with an in-progress limit of 2, behind S-0934."
  by: flai
  at: 2026-12-11T06:40:53Z
finalized:
  by: alex
  at: 2026-12-11T04:46:43Z
---
# S-0933 The dashboard cannot make a story from an issue an open story recorded on its branch, because flai issue story --story leaves its Remediation edit uncommitted in that story's worktree

## Goal

This story remediates [I-0456](../../../design/issues/I-0456-the-dashboard-cannot-make-a-story-from-an-issue-an-open-story-recorded-on-its.md), "The dashboard cannot make a story from an issue an open story recorded on its branch, because flai issue story --story leaves its Remediation edit uncommitted in that story's worktree". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0456 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0456 is closed with `flai issue close I-0456 --reason` saying what fixed it

## Tasks
- T-3960 flai issue story --story commits its Remediation edit on the recording story's branch, refusing during a rebase or a flai serve job in that worktree
- T-3961 The host method issue.story takes the recording story and passes it as --story
- T-3962 The Issues page makes a story from a branch issue, passing its recording story through POST /api/issues/:id/story
- T-3963 Close I-0456 with what fixed it

## Notes

Cost of delay inputs set by flai from I-0456. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-09T03:48:52Z, 2 days before this story; under one cycle counts as one).

### Planning

The solution is the fix proposed in I-0456's one instance, from S-0900:

- `flai issue story --story` commits its Remediation edit on the recording story's branch, as `issue new --commit` does, and refuses before it writes during an unfinished rebase or a flai serve job in that worktree.
- The host method `issue.story` takes `story`.
- `POST /api/issues/:id/story` passes it.
- The Issues page enables a branch issue's Create Story.

Touches, all files:

| Touch | Source |
|-------|--------|
| `flai/cmd/issue.go`, `flai/cmd/issue_test.go` | design: I-0456 names `newIssueStoryCmd`; co-change: `issue_test.go` changed in 85% of `issue.go`'s commits |
| `flai/cmd/storycommit.go` | layout: `beginStoryCommit` and `commitForStory`, the commit path `issue new --commit` takes |
| `flai/internal/mcpserver/issues.go`, `flai/internal/mcpserver/issues_test.go` | co-change (23%), and layout: the MCP tool `issue_story` has the same `--story` behaviour |
| `flai/internal/hostapi/writes_items.go`, `flai/internal/hostapi/writes_test.go` | design: I-0456 names `issue.story`; co-change lists `writes.go` and its test, but the method lives in `writes_items.go` |
| `flaiover/src/routes/api/issues/[id]/story/+server.ts`, `flaiover/src/routes/api/issues/issues.test.ts` | design: I-0456 names the route; layout: its test |
| `flaiover/src/lib/components/IssueStories.svelte`, `flaiover/src/lib/components/IssueStories.svelte.test.ts` | design: I-0456 names the Issues page's disabled Create Story; layout: the component and its test |
| `docs/users/flai.md`, `docs/users/flai-reference.md` | co-change (38%, 46%); the reference is generated from the command's help |
| `docs/users/flaiover.md` | layout: the user guide for the Issues page |
| `design/system/continuous-improvement.md` | layout: § Cadence says the issue is that story's to commit |
| `design/system/flaiover-dashboard.md` | layout: the `POST /api/issues/:id/story` row of § API |

T-3963 adds the I-0456 file and `design/issues/summary.md`, which sit in flai's built-in shared set. Co-change also listed `docs/operators/settings.md`, `flai/internal/issues/*`, `flai/internal/check/check.go`, and `flaiover/src/lib/server/agent.ts`. I left them out: the fix adds no setting, `issues.LinkStory` already writes the line, and `agent.ts` already allows `issue.story`. The story declared no touches, and it has no `after`.

Forecast: 2h, against `flai forecast`'s 36m (117 s per unit of size over 226 improvement stories, times size 18). I raised it because the work is four sequential tasks across flai, the host API, and flaiover, each with tests and docs, and the close-out runs the integration, smoke, and flaiover tiers. S-0931, a single-file flai fix forecast at 45m, took 60m. Delivery moves to 2026-12-11T09:05:00Z, which is flai's 07:41Z plus the added 84m.

Cost of delay: 25 USD a week, as `flai cod` gives it from the operator's input of 10m lost per 168h cycle at 150 USD an hour. I left it unadjusted: the issue has one occurrence, and nothing else in the story suggests a different figure.

### Accepted by the orchestrator

- Verified: 8b2618f5baaf4b36b5bd50edf6938665a8638473
- At: 2026-12-11T07:53:40Z

Verdict: accept. Both criteria are met at 8b2618f5baaf, no defect found, and tests cover the CLI, MCP, host API, and dashboard paths.
- 1: flai/cmd/issue.go, flai/cmd/storycommit.go, flai/cmd/issue_test.go, flai/internal/storygit/commit.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, flai/internal/mcpserver/issues.go, flai/internal/mcpserver/issues_test.go, flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_test.go, flaiover/src/routes/api/issues/[id]/story/+server.ts, flaiover/src/routes/api/issues/issues.test.ts, flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts
- 2: design/issues/I-0456-the-dashboard-cannot-make-a-story-from-an-issue-an-open-story-recorded-on-its.md, design/issues/summary.md
