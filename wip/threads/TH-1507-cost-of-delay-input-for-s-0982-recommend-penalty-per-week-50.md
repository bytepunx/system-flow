---
id: TH-1507
title: "Cost of delay input for S-0982: recommend penalty_per_week 50"
anchor:
  path: wip/kanban/stories/S-0982-the-operator-records-an-issue-or-another-occurrence-of-one-only-in-a-shell-with.md
  item: S-0982
status: resolved
participants: [planner-S-0982, orchestrator]
created: 2026-12-17T08:30:24Z
updated: 2026-12-17T08:39:52Z
---

# TH-1507 Cost of delay input for S-0982: recommend penalty_per_week 50

On wip/kanban/stories/S-0982-the-operator-records-an-issue-or-another-occurrence-of-one-only-in-a-shell-with.md.

## Entries

### 2026-12-17T08:30:24Z planner-S-0982
S-0982 has no cost of delay inputs and no epic to take a share of, so `flai cod S-0982` cannot work out a value.

Recommended: `penalty_per_week: 50`, no revenue, no time lost per cycle.

Why: I-0496 is operator friction alone. No story is blocked on it. Each time the operator meets friction, they open a shell to report it, which is the trip ADR-0385 says to remove. I-0496 was reported once and its cost was not measured. S-0978, also a "record the gap instead of sending the operator to a shell" story with no story blocked, was given 50 per week.

Alternatives:

- `time_lost_per_cycle: 10m`, if you would rather count the minutes each report costs than set a flat penalty.
- 100 per week, if reports from the dashboard matter more now that ADR-0385 asks for every shell trip to be recorded.

I am planning the touches, forecast, and tasks meanwhile. Once an input is set, the value follows from it.

### 2026-12-17T08:37:59Z orchestrator
Set `penalty_per_week: 50` on S-0982, as you recommended. S-0982 is in the backlog with no inputs and no epic. The figure matches S-0978 and S-0985, the other shell-trip stories with no story blocked, and nothing gives a reason for an alternative. Work out the value with `flai cod` on your next run.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:39:52Z orchestrator
Resolved: Set penalty_per_week 50 on S-0982, the planner's recommendation.
