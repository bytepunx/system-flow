---
id: S-0859
type: story
nature: improvement
title: The acceptance's rebase cannot settle the orchestrator's role file and the strategic-agents convention when two stories each add sentences to one of their one-line paragraphs, so the story is sent back
status: done
owner: alex
created: 2026-11-29T07:35:39Z
updated: 2026-11-29T09:23:21Z
transitions:
  - to: ready
    at: 2026-11-29T08:01:57Z
    by: orchestrator
  - to: in-progress
    at: 2026-11-29T08:02:23Z
    by: agent-S-0859
  - to: review
    at: 2026-11-29T08:42:23Z
    by: agent-S-0859
  - to: done
    at: 2026-11-29T09:23:21Z
    by: orchestrator
tags: [flai, sync, merge]
topics: [git]
touches: [flai/internal/storygit/mdmerge.go, flai/internal/storygit/mdmerge_test.go, flai/internal/issues/generated.go, flai/internal/issues/generated_test.go, design/system/workflow.md, docs/users/flai.md, design/adrs/README.md, design/issues/I-0425-the-acceptance-s-rebase-cannot-settle-the-orchestrator-s-role-file-and-the.md, design/adrs/0333-a-section-merge-merges-a-front-matter-block-scalar-both-sides-change-by-its.md, design/issues/summary.md, design/system/flai-cli.md, design/issues/I-0433-a-rebase-cannot-settle-an-issue-file-whose-close-on-the-branch-meets-the.md, design/issues/I-0428-flai-stream-sync-flags-a-rebased-issue-bump-as-undoing-main-s-change-because.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2412
  priced_by: harness
  turns:
    - day: 2026-11-29
      ceremony: 3
      work: 101
  models:
    - model: claude-opus-5-5
      input: 416
      output: 104472
      cache_read: 35968129
      cache_write: 755988
      cost: 14.0252
  strategic:
    - kind: planner
      seconds: 264
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 3
          output: 2061
          cache_read: 148233
          cache_write: 7598
          cost: 0.0127
        - model: claude-opus-5-5
          input: 57
          output: 20825
          cache_read: 4089653
          cache_write: 161801
          cost: 2.5291
    - kind: orchestrator
      seconds: 233
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 79
          output: 582
          cache_read: 2922264
          cache_write: 341746
          cost: 1.0566
        - model: claude-sonnet-5-5
          input: 4
          output: 35
          cache_read: 13939
          cache_write: 19584
          cost: 0.0277
cost_of_delay:
  inputs:
    time_lost_per_cycle: 20m
    by: flai
    at: 2026-11-29T07:35:39Z
  value: 50
  by: planner-S-0859
  at: 2026-11-29T07:43:02Z
forecast:
  duration: 1h30m
  delivery: 2026-11-29T09:20:00Z
  basis: "flai forecast's 23m (125 s per unit over 44 medium improvement stories, size 11) raised to 1h30m: a reproduction and an ADR before two merge changes, against S-0857's 75m for one merge rule in the same code"
  by: planner-S-0859
  at: 2026-11-29T07:43:02Z
finalized:
  by: orchestrator
  at: 2026-11-29T07:43:21Z
---
# S-0859 The acceptance's rebase cannot settle the orchestrator's role file and the strategic-agents convention when two stories each add sentences to one of their one-line paragraphs, so the story is sent back

## Goal

This story remediates [I-0425](../../../design/issues/I-0425-the-acceptance-s-rebase-cannot-settle-the-orchestrator-s-role-file-and-the.md), "The acceptance's rebase cannot settle the orchestrator's role file and the strategic-agents convention when two stories each add sentences to one of their one-line paragraphs, so the story is sent back". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0425 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0425 is closed with `flai issue close I-0425 --reason` saying what fixed it

## Tasks
- T-3665 Reproduce the five stops of S-0852's acceptance and propose the fix in an ADR
- T-3666 The section merge settles a front matter block scalar both sides change, by its lines, sentences, and words
- T-3667 A rebase merges by sections the template's and the baseline's copies of design markdown, as T-3665's ADR decides
- T-3668 workflow.md and the users guide say what the section merge now settles, and I-0425 is closed

## Notes

Cost of delay inputs set by flai from I-0425. time_lost_per_cycle 20m: 20m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-11-29T07:08:57Z, 0 days before this story; under one cycle counts as one).

### Planning

Touches. `flai touches suggest` had nothing to start from, since the story declared none. Each touch below comes from the issue's instance, the code layout, or the design:

| Touch | Source | Why |
|-------|--------|-----|
| `flai/internal/storygit/mdmerge.go`, `mdmerge_test.go` | layout | `frontEntries` keeps a multi-line front matter key whole, and the role file's changed paragraphs lie in its `start:` block scalar (T-3666) |
| `flai/internal/issues/generated.go`, `generated_test.go` | layout | `sharedMarkdown` takes only the design and docs folders and `claims.shared`, so the `template/root/` copies and `flai/internal/roles/baseline/orchestrator.md` are never merged (T-3667) |
| `flai/internal/storygit/sync_test.go` | layout | the rebase-level test beside `TestSyncMergesASharedMarkdownFileBySectionsAndStopsOnOneItCannotSettle` (T-3667) |
| `design/adrs/README.md` | design | the generated index the new ADR joins; the ADR's own file is named once T-3665 writes it, and task done widens the touches (T-3665) |
| `design/system/workflow.md` | design | § Branches and collisions describes the section merge (ADR-0175, ADR-0276, ADR-0287, ADR-0314) (T-3668) |
| `docs/users/flai.md` | design | the **Shared documents** bullet says what a rebase settles (T-3668) |
| `design/issues/I-0425-…md` | declared | the second criterion closes it (T-3668) |

No folder touch is kept. Topic `git` was added: the story changes how a rebase settles a stop.

Forecast. `flai forecast` gave 23m: 125 s per unit of size over 44 medium improvement stories, times size 11. It is raised to 1h30m. The story reproduces five stops and writes an ADR before it changes two merge rules. S-0857, one merge rule in the same code, took 75m of agent time. Delivery assumes a start soon after the operator finalizes it.

Cost of delay. `flai cod` gives 50.00 USD a week, from the operator's input of 20m lost per 168h cycle at 150 USD an hour. It stands. The role files and the strategic-agents convention are hub files many orchestrator stories edit, so the issue will likely recur, but the input is the operator's to raise.

No `after`: the story reads no output of an open story.

### Accepted by the orchestrator

- Verified: f467a73887c7e7c2bc6982eb53bb74244a201aff
- At: 2026-11-29T09:23:21Z

Verdict: pass at f467a73887c7e7c2bc6982eb53bb74244a201aff
- 1: flai/internal/storygit/mdmerge.go, flai/internal/storygit/mdmerge_test.go, flai/internal/issues/generated.go, flai/internal/issues/generated_test.go, design/adrs/0333-a-section-merge-merges-a-front-matter-block-scalar-both-sides-change-by-its.md, design/system/workflow.md, design/system/flai-cli.md, docs/users/flai.md
- 2: design/issues/I-0425-the-acceptance-s-rebase-cannot-settle-the-orchestrator-s-role-file-and-the.md, design/issues/summary.md

### Removals kept

- `design/issues/I-0425-the-acceptance-s-rebase-cannot-settle-the-orchestrator-s-role-file-and-the.md`, kept by orchestrator at 2026-11-29T09:23:21Z: the close of I-0425 replaces main's updated: 07:35:39Z with its later 08:25:13Z, as the narrative's Decisions records
