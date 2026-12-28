---
id: TH-1635
title: "S-1067 stays a draft: it has no cost of delay value and no forecast delivery, and its tasks leave out the board files and design docs"
anchor:
  path: wip/kanban/stories/S-1067-a-story-reaches-review-with-no-thread-open-on-it-shows-as-awaiting-the-operator.md
  item: S-1067
status: resolved
participants: [orchestrator]
created: 2026-12-24T17:24:35Z
updated: 2026-12-28T20:22:57Z
---

# TH-1635 S-1067 stays a draft: it has no cost of delay value and no forecast delivery, and its tasks leave out the board files and design docs

On wip/kanban/stories/S-1067-a-story-reaches-review-with-no-thread-open-on-it-shows-as-awaiting-the-operator.md.

## Entries

### 2026-12-24T17:24:35Z orchestrator
**Recommended:** answer TH-1627 on E-0045, and have the planner fix the touches and tasks below on its next run. I finalize the story once it is valued, dated, and consistent.

`flai promote --drafts` says S-1067 is incomplete. It lacks:

- **A cost of delay value.** Neither S-1067 nor E-0045 has inputs, so `flai cod` refuses. The input is asked for on TH-1627, where my recommendation of `time_lost_per_cycle: 3h` on E-0045 waits for you. Once you decide it, I set it under `set_cost_of_delay`, and the planner works out this story's value.
- **A forecast delivery.** The forecast has a duration of 1h30m but no delivery date. The planner sets it on its next run.

Also inconsistent, to fix before it is finalized:

- **Touches that do not exist.** `template/design/workflows/board.md`, `template/design/conventions/work-management.md`, and `template/design/conventions/strategic-agents.md` name no file. The template's copies are under `template/root/design/`, which the touches also name. Drop the three.
- **Criterion 1's board files have no task.** No task touches `design/workflows/board.md`, `template/root/design/workflows/board.md`, `flai/internal/workflow/baseline/board.md`, or `flai/internal/workflow/baseline_test.go`. Add them to T-4541, or give them a task.
- **Criterion 6 has no task.** No task touches `design/system/workflow.md` or `design/system/flai-cli.md`. Add a task for them.
- **Criterion 2 names the board card and the story's page,** both in the dashboard, but no touch is under `flaiover/`. The Notes assume the block's reason already shows there. That holds only if the agent's check confirms it; otherwise the story needs flaiover touches.

The goal, the other criteria, the `after` on S-1061, S-1062, and S-1063, and the remaining tasks fit.

### 2026-12-28T20:22:57Z orchestrator
Resolved: Every gap it named is filled: S-1067 has a value and a delivery, the three dead touches are gone, T-4545 and T-4546 cover the board files and the designs, and T-4571 and T-4572 cover the dashboard.
