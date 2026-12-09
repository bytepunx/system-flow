---
id: S-0900
type: story
nature: remediation
title: The dashboard's issues page lists only main's issues, so an issue a story in progress recorded on its branch is invisible there until the story is accepted
status: done
owner: alex
created: 2026-12-09T00:06:10Z
updated: 2026-12-09T04:22:33Z
transitions:
  - to: ready
    at: 2026-12-09T00:43:47Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-09T01:21:18Z
    by: agent-S-0900
  - to: review
    at: 2026-12-09T04:21:15Z
    by: agent-S-0900
  - to: done
    at: 2026-12-09T04:22:33Z
    by: orchestrator
blocked:
  - from: 2026-12-09T02:49:42Z
    until: 2026-12-09T03:48:42Z
    reason: awaiting the operator on TH-1397
tags: [flai, flaiover]
topics: [issues, dashboard]
touches: [flai/cmd/issue.go, flai/cmd/issue_test.go, flai/internal/issues/stories.go, flai/internal/issues/stories_test.go, flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_test.go, flaiover/src/routes/api/issues/+server.ts, flaiover/src/routes/api/issues/issues.test.ts, flaiover/src/lib/issues.ts, flaiover/src/lib/issues.test.ts, flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts, "flaiover/src/routes/docs/[...path]/+page.svelte", flaiover/src/routes/docs/docs.svelte.test.ts, design/components/flaiover/src/lib/components/IssueStories.examples.json, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/users/flaiover.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, design/issues/I-0449-the-dashboard-s-issues-page-lists-only-main-s-issues-so-an-issue-a-story-in.md, design/issues/summary.md, design/issues/I-0456-the-dashboard-cannot-make-a-story-from-an-issue-an-open-story-recorded-on-its.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 7213
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 5
      hand_edits: 1
      work: 73
  models:
    - model: claude-opus-5-5
      input: 418
      output: 103561
      cache_read: 31005244
      cache_write: 1007934
      cost: 14.3062
  strategic:
    - kind: planner
      seconds: 117
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 4
          output: 14
          cache_read: 441967
          cache_write: 5182
          cost: 0.0306
        - model: claude-opus-5-5
          input: 40
          output: 5699
          cache_read: 3034646
          cache_write: 56026
          cost: 1.1234
    - kind: orchestrator
      seconds: 190
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 56
          output: 404
          cache_read: 1833022
          cache_write: 399465
          cost: 0.7479
        - model: claude-sonnet-5-5
          input: 4
          output: 31
          cache_read: 13793
          cache_write: 35032
          cost: 0.0408
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-09T00:06:10Z
  value: 25
  by: planner-S-0900
  at: 2026-12-09T00:36:59Z
forecast:
  duration: 58m
  delivery: 2026-12-09T02:06:00Z
  basis: "Its own forecast of 58m; 2nd in the pull order with an in-progress limit of 3, behind S-0895, S-0898, S-0899 and S-0918."
  by: flai
  at: 2026-12-09T00:43:50Z
finalized:
  by: orchestrator
  at: 2026-12-09T00:42:46Z
---
# S-0900 The dashboard's issues page lists only main's issues, so an issue a story in progress recorded on its branch is invisible there until the story is accepted

## Goal

This story remediates [I-0449](../../../design/issues/I-0449-the-dashboard-s-issues-page-lists-only-main-s-issues-so-an-issue-a-story-in.md), "The dashboard's issues page lists only main's issues, so an issue a story in progress recorded on its branch is invisible there until the story is accepted". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0449 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0449 is closed with `flai issue close I-0449 --reason` saying what fixed it

## Tasks
- T-3813 flai issue list --open-stories lists main's issues and those each story in progress or review recorded on its branch, marked with the story and its state
- T-3814 The host methods issue.list and issue.story take the open stories' branch issues: issue.list an open_stories option, issue.story the recording story
- T-3815 The Issues page lists the issues open stories recorded on their branches, each with its story and state, and makes a story from one
- T-3816 Describe the Issues page's branch issues and the host methods' new options in the dashboard's design and user docs
- T-3817 Close I-0449 with the reason the Issues page now lists the issues open stories recorded on their branches

## Notes

Cost of delay inputs set by flai from I-0449. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-07T23:42:24Z, 1 day before this story; under one cycle counts as one).

### Planning

Proposed fix, from I-0449's instance. `flai issue list` gains `--open-stories`, which lists main's issues and then those each story in progress or in review recorded on its branch, each marked with that story and its state (T-3813). The host method `issue.list` passes it as `open_stories`, and `issue.story` takes the recording story as `story`, so the operator can make a story from a branch issue before the recording story is accepted (T-3814). The Issues page lists those issues below its summary table (T-3815). `flai issue story --story` and the MCP tool already read an issue from a story's worktree; only the host method lacks `story`.

Layers: T-3813; then T-3814; then T-3815 and T-3816 together, which share no file; then T-3817.

Touches, all files, no folder:

- Layout: the explorer traced the read path and the create path. These are `flai/cmd/issue.go` (`newIssueListCmd`, `issue story --story`), `flai/internal/issues/stories.go` (`RecordedBy`, `RepoFor`), `flai/internal/hostapi/writes_items.go` and `writes_spec.go` (`issue.list`, `issue.story`, `needStory`), `flaiover/src/routes/api/issues/+server.ts` and `[id]/story/+server.ts`, `flaiover/src/lib/issues.ts`, `flaiover/src/lib/components/IssueStories.svelte` (the Issues page's picker, mounted by `flaiover/src/routes/docs/[...path]/+page.svelte`), and each one's test file. It also found the component's examples file.
- Co-change: `flai touches suggest` ranks `design/system/flai-cli.md` first, at 43%. Its `flai issue` row names the command's flags. `flaiover/src/routes/docs/[...path]/+page.svelte` and `docs.svelte.test.ts` changed with `IssueStories.svelte` in S-0879 and S-0881. `design/issues/summary.md` changes when T-3817 closes the issue.
- Design: `design/system/flaiover-dashboard.md` § Views, § API (S-0011), and § Writes; `docs/users/flaiover.md` § Docs; `docs/users/flai.md` § Record recurring friction. A new flag changes the generated `docs/users/flai-reference.md` and the flag table of `docs/operators/settings.md`, as the documentation convention's project additions say.
- Declared: `design/issues/I-0449-…md`, which the goal links.

`Review.svelte` is left out: it shares `issues.ts` with the Issues page, and the new field stays optional ([D-0707](../../../design/digest/D-0707-the-review-page-s-issues-section-is-not-refactored-onto-issuestories-svelte.md)).

Forecast: 58m, flai's figure on the 25 touches, kept. It matches a bottom-up sum: S-0881, the last change to the Issues page alone, took 1265 s of agent time. The Go command, the host method, the docs, and the close add about as much again. The first run, before touches, gave 6m on size 2, which undercounted the work.

Cost of delay: 25 USD a week, flai's figure from the operator's input of 10m lost per 168h cycle at 150 USD an hour, kept. The issue has one instance, so there is no reason to adjust it.

No `after`: the story reads no other open story's output.

### Scope

I-0449's "if possible" part, making a story from a branch issue before its recording story is accepted, moves to I-0456, as the operator confirmed on TH-1397. `issue.story` takes no recording story, since `flai issue story --story` leaves its Remediation edit uncommitted in the recording story's worktree (T-3814's Notes). The Issues page shows a branch issue's Create Story disabled until that story is accepted. S-0900 still closes I-0449, whose cause, issues invisible on the Issues page, is what it fixes.

### Accepted by the orchestrator

- Verified: a6390abd5d22f48987e83c303476fa6ae57dc25d
- At: 2026-12-09T04:22:33Z

Verdict: pass, verified at a6390abd5d22f48987e83c303476fa6ae57dc25d; close-out passed every step at the head
- 1: flai/cmd/issue.go, flai/cmd/issue_test.go, flai/internal/issues/stories.go, flai/internal/issues/stories_test.go, flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_test.go, flaiover/src/routes/api/issues/+server.ts, flaiover/src/routes/api/issues/issues.test.ts, flaiover/src/lib/issues.ts, flaiover/src/lib/issues.test.ts, flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts, flaiover/src/routes/docs/[...path]/+page.svelte, flaiover/src/routes/docs/docs.svelte.test.ts
- 2: design/issues/I-0449-the-dashboard-s-issues-page-lists-only-main-s-issues-so-an-issue-a-story-in.md, design/issues/summary.md
