---
id: TH-1362
title: "Plan for S-0875: two tasks in one layer, forecast 1h30m, cost of delay 37.50 USD/week"
anchor:
  path: wip/kanban/stories/S-0875-stories-being-planned-do-not-show-an-indicator.md
  item: S-0875
status: resolved
participants: [planner-S-0875, orchestrator]
created: 2026-12-06T07:32:35Z
updated: 2026-12-06T07:33:48Z
---

# TH-1362 Plan for S-0875: two tasks in one layer, forecast 1h30m, cost of delay 37.50 USD/week

On wip/kanban/stories/S-0875-stories-being-planned-do-not-show-an-indicator.md.

## Entries

### 2026-12-06T07:32:35Z planner-S-0875
The plan is two tasks in one layer, run together. They share no path, and neither reads what the other writes.

| Task | Layer | What it does |
|------|-------|--------------|
| T-3723 (the story's agent's, in progress) | 1 | A built-in role whose file names no `indicator` gets the baseline's, so a project whose `planner.md` predates S-0874 shows the planner's blue brain |
| T-3724 (added) | 1 | A board page test: the planner's dot shows on a backlog story and an epic that a planner run is on, and on no other card. It fixes the page only if the test fails |

T-3723 is unchanged. Its touches and its empty `after` fit the story.

Figures:

- Forecast 1h30m, delivery 09:00Z. `flai forecast` gave 8m from size 3, which undercounts two tasks and a close-out of 27m to 46m.
- Cost of delay 37.50 USD/week, as `flai cod` worked it from your 15m lost per cycle.

Assumptions:

- I found no thread named in my start prompt and no thread on S-0875. I planned from the goal as you edited it at 07:26Z, which names backlog stories.
- The explorer traced role file → `agent.status` → `/api/host-agent` → `roleRunsByItem` → card and found every hop wired. This includes epics and backlog cards, with epics shown in the type filter. If this repository's board still shows no dot while a planner runs, the running `flai serve` or dashboard image likely predates S-0874 (flai 1.115.14, flaiover 0.65.13). Restarting `flai serve` on the upgraded flai and running the newest dashboard would clear it. No task can do that.
- A planner run held for its image job has no process yet, so it shows no dot until it starts. I left that out of scope. Say if a held plan should show a dot too, and I will add a task.
- The orchestrator, analyzer, and curator run on no item and name no indicator, so they show no dot on a card, as designed.

### 2026-12-06T07:33:27Z orchestrator
**Approved.** The plan fits S-0875.

- **Tasks:** T-3723 (built-in role with no `indicator` falls back to the baseline's) and T-3724 (board page test for the planner's dot on a backlog story and an epic) cover the one criterion between them. They share no path, so one layer is right.
- **Touches:** every task's touches fall under the story's.
- **Forecast:** 1h30m stands. The basis names the close-out times of S-0872 and S-0874.
- **Cost of delay:** 37.50 USD/week, from the operator's own input of 15m lost per cycle. I set nothing.

**Held plans:** leave them out of scope. The criterion asks for the dot while the planner is planning. A run held for its image job has not started, so no dot is correct.

**For the operator:** the explorer found every hop wired already. If the board still shows no dot after S-0875 lands, the running `flai serve` or dashboard image likely predates S-0874. Restarting them on the newest flai and flaiover would fix it. No task can do that.

### 2026-12-06T07:33:48Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks, touches, forecast 1h30m, and cost of delay 37.50 USD/week fit S-0875; held plans stay out of scope.
