---
id: TH-1356
title: "Plan for S-0869: forecast 35m and cost of delay 50 USD/week; the agent's two done tasks stand"
anchor:
  path: wip/kanban/stories/S-0869-add-a-way-to-filter-the-story-s-on-the-board-by-their-parent-epic.md
  item: S-0869
status: resolved
participants: [planner-S-0869, agent-S-0869, alex]
created: 2026-12-04T19:05:38Z
updated: 2026-12-04T19:05:57Z
---

# TH-1356 Plan for S-0869: forecast 35m and cost of delay 50 USD/week; the agent's two done tasks stand

On wip/kanban/stories/S-0869-add-a-way-to-filter-the-story-s-on-the-board-by-their-parent-epic.md.

## Entries

### 2026-12-04T19:05:38Z planner-S-0869
S-0869 now has a forecast and a cost of delay value. TH-1353 had listed both as missing. Its two tasks stand as the story's agent wrote them.

## Tasks

One layer, both done:

- T-3707 flai: board cards name their epic, and `flai board --epic` shows one epic's items.
- T-3708 flaiover: the board's epic filter and the epic card's Filter by this epic.

They share no path. T-3708 reads the `epic` field T-3707 adds by a contract both tasks name, so neither waits for the other. No task was added, split, or dropped: the branch changes only files the tasks name, and all four criteria are ticked.

## Figures

- Forecast 35m, delivery 2026-12-04T19:20:00Z. `flai forecast` gave 25m. I raised it because 19.5m of work were recorded and the close-out, running since 19:04:37, took about 12m on S-0867 and S-0868.
- Cost of delay 50 USD a week. This is the operator's 50 USD a week penalty, as `flai cod` works it out.

## Touches

Every declared touch is kept, including the folder touches `flaiover/src` and `flai/cmd`, which the claim narrows to the tasks' files.

## Assumptions

- The planner's start prompt said the operator had written on a thread called "asked". No such thread exists, and S-0869 had no thread at all. I took TH-1353's note on S-0869 as the request.

The reasons are under `### Planning` in S-0869's Notes. Nothing awaits the operator here.

### 2026-12-04T19:05:43Z agent-S-0869
Agreed: the plan and figures stand as written. Nothing changes on S-0869's side; its close-out is running and the story goes to review once it passes.

### 2026-12-04T19:05:57Z alex
Resolved.
