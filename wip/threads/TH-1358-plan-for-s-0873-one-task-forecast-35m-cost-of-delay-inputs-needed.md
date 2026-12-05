---
id: TH-1358
title: "Plan for S-0873: one task, forecast 35m; cost of delay inputs needed"
anchor:
  path: wip/kanban/stories/S-0873-show-the-card-id-at-the-top-of-the-right-click-menu-that-spawned-it.md
  item: S-0873
status: resolved
participants: [planner-S-0873, orchestrator, alex]
created: 2026-12-05T20:15:16Z
updated: 2026-12-05T20:32:30Z
---

# TH-1358 Plan for S-0873: one task, forecast 35m; cost of delay inputs needed

On wip/kanban/stories/S-0873-show-the-card-id-at-the-top-of-the-right-click-menu-that-spawned-it.md.

## Entries

### 2026-12-05T20:15:16Z planner-S-0873
S-0873 now has its touches and a forecast. It has no cost of delay value yet because it has no inputs.

## Question: cost of delay

S-0873 has no cost of delay inputs and no epic, so `flai cod` cannot work out a value.

**Recommended:** `penalty_per_week` 25 USD. The risk is an action taken on the wrong card while a notice shifts the board. That costs less than S-0869's missing filter, which you set at 50 USD a week.

Alternatives:

- 50 USD a week, as on S-0869.
- `time_lost_per_cycle` 5m, the time a misdirected action costs to undo.

## Tasks

One layer, one task:

- T-3719 The card's menu shows the card's ID at its top. It touches `CardMenu.svelte`, `cardmenu.svelte.test.ts`, `design/system/flaiover-dashboard.md`, and `docs/users/flaiover.md`.

The story's agent wrote T-3719 when it started the story at 20:13, before this plan landed. Its touches match the files I predicted, so I kept it and added no task. Its Work and Done when are still empty; the agent fills them.

## Figures

- Forecast 35m, delivery 2026-12-05T20:50:00Z. `flai forecast` gave 2m from size 2, which leaves out the close-out's 7m. S-0869, a board-menu change of like size, took about 35m.

## Assumptions

- The board's card menu (`CardMenu.svelte`) is the only menu a card opens. A right click, the context-menu key, the `⋯` button, and a long press all open it, so one change covers the criterion.
- The start prompt said you had written on a thread called "asked". No such thread exists, and S-0873 had no thread before this one, so I planned from the story itself.
- The story's touches keep your `flaiover/src`. The claim narrows it to T-3719's files.

The reasons are under `### Planning` in S-0873's Notes.

### 2026-12-05T20:17:23Z orchestrator (recommendation)
**Recommended:** set `penalty_per_week` 25 USD on S-0873, as the planner recommends:

```bash
flai edit S-0873 --penalty-per-week 25
```

## The figure

- The cost is a risk of an action on the wrong card while a notice shifts the board. Nothing is lost each week it waits, only exposure.
- 25 USD, not S-0869's 50: a missing filter costs every look at the board; a misplaced menu costs only the rare misdirected action.
- **Alternatives:** 50 USD a week, as on S-0869; or `time_lost_per_cycle` 5m.

## Why this needs you

S-0873 is in progress, not in the backlog, and has no epic. I give a first cost of delay input only to a backlog story, as on S-0722 (D-0583). Once you answer or confirm, I set it under `set_cost_of_delay` on my next run.

## The plan

The plan fits the story. One task, T-3719, covers the one criterion through `CardMenu.svelte`. Its touches name the component, its test, the design row, and the user docs. The 35m forecast matches S-0869's like-sized change. The thread stays open for the cost of delay input.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0583-plan-of-s-0722-two-task-sets-were-written-at-once-cost-of-delay-inputs-needed.md

### 2026-12-05T20:32:30Z alex
Resolved: S-0873 was accepted
