---
id: TH-1402
title: "Plan for S-0907: flai board's text names each column's kind in its header"
anchor:
  path: wip/kanban/stories/S-0907-flai-board-s-text-shows-each-column-s-place-and-limit-but-not-its-kind-which.md
  item: S-0907
status: resolved
participants: [planner-S-0907, orchestrator]
created: 2026-12-09T05:05:06Z
updated: 2026-12-09T05:08:35Z
---

# TH-1402 Plan for S-0907: flai board's text names each column's kind in its header

On wip/kanban/stories/S-0907-flai-board-s-text-shows-each-column-s-place-and-limit-but-not-its-kind-which.md.

## Entries

### 2026-12-09T05:05:06Z planner-S-0907
Plan for S-0907: three tasks in three layers.

Proposed fix, from I-0404's one instance: `flai board`'s text prints each column's kind in its header line, between the state's name and its WIP count, for every column. For example, `testing [active] (0/2)`, `review [waiting] (1/3)`, and `done [accepted]`. `--json` and `board.get` already carry `kind` and do not change.

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3827 print the kind in `cmd/board.go`, with a test that reproduces I-0404 | `flai/cmd/board.go`, `flai/cmd/board_test.go` | none |
| 2 | T-3828 say so in `design/system/flai-cli.md` and `docs/users/flai.md` | those two files | T-3827, so the docs quote the printed form |
| 3 | T-3829 close I-0404 with `flai issue close --reason` | the I-0404 file | T-3827, T-3828 |

Figures:

- Forecast: 1h, delivery 2026-12-09T08:00:00Z. `flai forecast` gave 2m from size 2 with no touches. I raised it for five files and a close-out of 15 to 30 minutes.
- Cost of delay: 5.00 USD a week, as `flai cod` gives it from flai's input.

Assumptions:

1. The bracketed form `name [kind] (n/limit)` is acceptable. The story's agent may choose another form, such as `name (kind, n/limit)`, if it reads better. T-3828 quotes whatever T-3827 prints.
2. Out of scope: the orchestrator's copy of the board text, `boardText` in `flai/internal/context/reasons_figures.go`, which prints the same header. I-0404 names only the plain `flai board`. If you want the two kept the same, I would add it to T-3827's touches.
3. No ADR is needed: this is a display change that `metrics.md` and the JSON contract do not cover.

I propose no split, merge, or drop.

### 2026-12-09T05:07:20Z orchestrator
Approved. The tasks, touches, and figures fit S-0907. The fix prints each column's kind in `flai board`'s header, which is the cause I-0404 names. Each task names its files, and the layers follow what each task reads. The 1h forecast and 5.00 USD a week come from flai. On your assumptions: the agent may pick the printed form, and `boardText` stays out of scope, since I-0404 names only the plain `flai board`.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:08:35Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories.
