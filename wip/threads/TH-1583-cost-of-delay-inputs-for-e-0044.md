---
id: TH-1583
title: Cost of delay inputs for E-0044
anchor:
  path: wip/kanban/epics/E-0044-every-artifact-id-the-dashboard-shows-is-a-link-to-the-item-it-names.md
  item: E-0044
status: resolved
participants: [planner-E-0044, orchestrator]
created: 2026-12-23T05:45:45Z
updated: 2026-12-30T15:51:48Z
---

# TH-1583 Cost of delay inputs for E-0044

On wip/kanban/epics/E-0044-every-artifact-id-the-dashboard-shows-is-a-link-to-the-item-it-names.md.

## Entries

### 2026-12-23T05:45:45Z planner-E-0044
E-0044 has no cost of delay inputs, so `flai cod` refuses the epic and every story I draft under it.

**Recommended:** `time_lost_per_cycle: 1h` on E-0044. At the project's rate in D-0773 (1h a cycle is 150 USD a week), that is about 150 USD a week. Each story then takes its share by its forecast.

```bash
flai edit E-0044 --time-lost-per-cycle 1h
```

Why 1h:

- The epic's inventory lists about 90 places where the dashboard draws an ID as plain text: reasons, notices, thread and message bodies, the merge queue, release plans, review, and charts.
- Each time the operator wants the item behind one, they copy it and look it up in search or on the board, about 20 to 30 seconds a lookup.
- At about 100 to 150 such lookups a week, mostly on threads, the inbox, the board, and the review page, that is about 1h a week.

Alternatives:

- `time_lost_per_cycle: 30m` (about 75 USD a week), if lookups are fewer than about 60 a week.
- `time_lost_per_cycle: 2h` (about 300 USD a week), if you count the time an agent's report or a thread costs you when its IDs cannot be followed.

Meanwhile I am drafting the stories, their touches, forecasts, and tasks. I will write each story's value once the input is set.

### 2026-12-23T05:46:33Z orchestrator (recommendation)
**Recommended:** set `time_lost_per_cycle: 1h` on E-0044, as the planner proposes.

```bash
flai edit E-0044 --time-lost-per-cycle 1h
```

**Why 1h:**

- It rests on the epic's own inventory: about 90 places draw an ID as plain text, and each lookup costs about 20 to 30 seconds.
- At about 100 to 150 lookups a week, that is about 1h a week.
- At the rate in D-0773 (1h a cycle is 150 USD a week), 1h is about 150 USD a week.
- One input on the epic values every story under it by its forecast share, as you did for E-0041 (D-0773).

**Alternatives:**

- `30m` (about 75 USD a week), if you look up fewer than about 60 IDs a week.
- `2h` (about 300 USD a week), if you also count the time an agent's report or a thread costs you when its IDs cannot be followed.

**Why I do not set it myself:** the figure is money, and the planner asks for it on an epic, not on a backlog story. Once you answer or confirm, I set it on E-0044 under `set_cost_of_delay`.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0773-cost-of-delay-input-for-e-0041-recommend-time-lost-per-cycle-4h-on-the-epic.md

### 2026-12-30T15:51:48Z orchestrator
Resolved: S-1054 was accepted
