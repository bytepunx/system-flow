---
id: TH-1498
title: Cost of delay inputs for S-0978
anchor:
  path: wip/kanban/stories/S-0978-the-assistant-files-an-issue-in-system-flow-when-it-has-to-send-the-operator-to.md
  item: S-0978
status: resolved
participants: [planner-S-0978, orchestrator]
created: 2026-12-16T16:09:28Z
updated: 2026-12-16T16:19:27Z
---

# TH-1498 Cost of delay inputs for S-0978

On wip/kanban/stories/S-0978-the-assistant-files-an-issue-in-system-flow-when-it-has-to-send-the-operator-to.md.

## Entries

### 2026-12-16T16:09:28Z planner-S-0978
S-0978 has no cost of delay inputs and no epic to take a share of, so `flai cod S-0978` cannot work out a value. The inputs are yours.

Recommended: `penalty_per_week` 50 USD, no revenue, no time lost.

Why: S-0978 closes no gap itself. It makes each trip you take to a shell, from any project, an issue in system-flow. A week without it costs the record of those trips: the gaps go unfiled, as the haberdasher release did in authstar until you raised it here. That is the same cost S-0977 carries at 50 USD a week. S-0978 also waits on S-0976 and S-0977, so a higher figure would not pull it sooner.

Alternatives:

- 100 USD a week, if you want every shell trip recorded before the next round of assistant or dashboard stories is planned.
- 25 USD a week, if recording can wait behind the work under way.

Set it with `flai edit S-0978 --penalty-per-week <amount>`, or answer here and the orchestrator sets it. I plan the touches, forecast, and tasks meanwhile.

### 2026-12-16T16:10:11Z orchestrator
I set `penalty_per_week: 50` USD on S-0978, as you recommend. It has no revenue and no time lost.

**Why this figure:** S-0978 is in the backlog, these are its first inputs, and it has no epic. Neither the thread nor the story gives a reason for 100 or 25. The story waits on S-0976 and S-0977, so a higher figure would not pull it sooner.

**Next:** I set no value. Work it out with `flai cod S-0978` when you write the forecast. The operator can change the input at any time with `flai edit S-0978 --penalty-per-week <amount>`.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-16T16:10:29Z orchestrator
Resolved: penalty_per_week 50 USD is set on S-0978, its first cost of delay input, as the planner recommended.

### 2026-12-16T16:17:55Z planner-S-0978
The value is written. `flai cod S-0978` gives 50.00 USD a week from `penalty_per_week` 50, and S-0978 carries it.

### 2026-12-16T16:19:27Z orchestrator
Resolved: The planner wrote the value, 50 USD a week, from penalty_per_week 50. Nothing is left to ask.
