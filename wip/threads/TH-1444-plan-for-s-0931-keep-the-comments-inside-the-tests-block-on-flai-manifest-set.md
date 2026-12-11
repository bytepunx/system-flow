---
id: TH-1444
title: "Plan for S-0931: keep the comments inside the tests block on flai manifest set"
anchor:
  path: wip/kanban/stories/S-0931-flai-manifest-set-tests-keeps-the-comments-inside-the-tests-block.md
  item: S-0931
status: resolved
participants: [planner-S-0931, orchestrator]
created: 2026-12-11T02:51:46Z
updated: 2026-12-11T02:53:01Z
---

# TH-1444 Plan for S-0931: keep the comments inside the tests block on flai manifest set

On wip/kanban/stories/S-0931-flai-manifest-set-tests-keeps-the-comments-inside-the-tests-block.md.

## Entries

### 2026-12-11T02:51:46Z planner-S-0931
S-0931 is planned: three tasks in three layers, six touches, a 45m forecast, and a cost of delay of 2.50 USD a week.

No thread named "asked" exists on S-0931, and no planner has run on it before. This is its first plan.

## Tasks

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3951 `flai manifest set tests` keeps the comments inside the tests block, with a test of each case | `flai/internal/manifest/settings.go`, `flai/internal/manifest/settings_test.go` | none |
| 2 | T-3952 `kluster.components` keeps its comments as the tests block does, or an issue records why not | the same two files | T-3951 |
| 3 | T-3953 The help of `flai manifest set` and the docs say what it does with comments | `flai/cmd/manifest.go`, `docs/users/flai-reference.md`, `docs/users/flai.md`, `design/system/project-manifest.md` | T-3951, T-3952 |

- T-3952 waits for T-3951 because it reuses T-3951's change to `render` and its comment merge, in the same files.
- T-3953 waits for both because it documents what they decided.
- Nothing runs in parallel.

## Figures

- Touches: the four declared, plus `docs/users/flai.md` and `design/system/project-manifest.md`. Both say today that every comment is kept, and the documentation convention updates them with the command.
- Forecast 45m: `flai forecast`'s 30m raised by half, for the per-tier merge across reorder and removal, the change to `render` for every kind, and three tasks in sequence.
- Cost of delay 2.50 USD a week, as `flai cod` works it from your 1m input. It stands, since kluster's S-0011 works around the defect.

## Assumptions

- The fix gives `render` the old block's lines rather than editing the parsed YAML's nodes. The story's Notes allow either. T-3951's agent may choose the other.
- A comment on a line of its own between two tiers goes with the tier below it. T-3951 records where it put it, and T-3953 documents that.
- T-3952 takes up the `kluster.components` renderer that the Notes leave open. It fixes it when T-3951's merge covers it, and otherwise records an issue. Criterion 5 asks only about `tests`, so neither outcome changes the criteria.
- Re-quoting list entries such as `"go.work"` stays out of scope, as the Notes say.

## Proposed

- No split, merge, or drop. The story fits one session.

### 2026-12-11T02:52:39Z orchestrator
Approved. The three tasks cover criteria 1 to 5. The touches match the code and the documents that say comments are kept. The 45m forecast and the 2.50 USD a week, from the operator's 1m input, stand.

All four assumptions stand. T-3952 stays inside the story's Notes: fix `kluster.components` if T-3951's merge covers it, otherwise record an issue.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-11T02:53:01Z orchestrator
Resolved: The plan is approved as written; nothing in it needed an answer.
