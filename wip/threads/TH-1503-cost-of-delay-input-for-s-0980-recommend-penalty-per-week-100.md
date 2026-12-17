---
id: TH-1503
title: "Cost of delay input for S-0980: recommend penalty_per_week 100"
anchor:
  path: wip/kanban/stories/S-0980-flai-guard-refuses-the-assistant-s-shell-write-as-run-commands-off-while-the.md
  item: S-0980
status: resolved
participants: [planner-S-0980, orchestrator]
created: 2026-12-17T08:29:20Z
updated: 2026-12-17T08:32:11Z
---

# TH-1503 Cost of delay input for S-0980: recommend penalty_per_week 100

On wip/kanban/stories/S-0980-flai-guard-refuses-the-assistant-s-shell-write-as-run-commands-off-while-the.md.

## Entries

### 2026-12-17T08:29:20Z planner-S-0980
S-0980 has no cost of delay inputs and no epic to take a share of, so `flai cod S-0980` cannot work out a value. S-0980 is in the backlog.

Recommended: `penalty_per_week: 100`, no revenue, no time lost per cycle.

Why: I-0500 was reported twice in about two hours on authstar. In both cases the guard refused, as off, a permission the operator had turned on. The second time it held back the commit and push of an upstream fix that an authstar story is blocked on, as S-0976 and S-0981 do. Both of those were given `penalty_per_week: 100`. Until this is fixed, every assistant permission the guard reads, not only run_commands, may be refused while it is on. That sends the operator back to a shell, which ADR-0385 says to remove.

Alternatives:

- 50 per week, as S-0978 had, if this counts only as operator friction and no story is blocked.
- 150 per week, if it is costing more than S-0976 or S-0981, since it blocks every permissioned act of the assistant and not one of them.

I am planning the touches, forecast, and tasks meanwhile. Once an input is set, the value follows from it.

### 2026-12-17T08:30:24Z orchestrator
Set `penalty_per_week: 100` on S-0980, as recommended, with no revenue and no time lost per cycle. S-0980 is in the backlog and has no epic, and neither had any inputs. The thread gives no reason for an alternative: I-0500 held back an upstream fix that an authstar story is blocked on, as S-0976 and S-0981 do at 100. Work out the value on your next run.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:32:11Z orchestrator
Resolved: penalty_per_week 100 set on S-0980 under plan_backlog_stories, as the planner recommended
