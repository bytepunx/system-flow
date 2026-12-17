---
id: TH-1505
title: "Cost of delay input for S-0984: recommend penalty_per_week 25"
anchor:
  path: wip/kanban/stories/S-0984-a-formula-is-run-by-hand-only-in-a-shell-with-flai-formula-run.md
  item: S-0984
status: resolved
participants: [planner-S-0984, orchestrator]
created: 2026-12-17T08:29:53Z
updated: 2026-12-17T08:32:12Z
---

# TH-1505 Cost of delay input for S-0984: recommend penalty_per_week 25

On wip/kanban/stories/S-0984-a-formula-is-run-by-hand-only-in-a-shell-with-flai-formula-run.md.

## Entries

### 2026-12-17T08:29:53Z planner-S-0984
S-0984 has no cost of delay inputs and no epic to take a share of, so `flai cod S-0984` cannot work out a value.

Recommended: `penalty_per_week: 25`, no revenue, no time lost per cycle.

Why: I-0494 is operator friction with no story blocked. It was reported once (count 1, cost not measured), found while listing shell steps for ADR-0385, not met in use. Routine formula runs already avoid the shell: the board's Import starts `import`, and `flai serve` starts scheduled formulas such as `analysis-cadence`. Only a formula run by hand, with inputs the operator picks, sends the operator to a shell, and that is rare.

Alternatives:

- 50 per week, as S-0978 had, if a formula run by hand is something you expect to do weekly.
- 10 per week, if you do not expect to run a formula by hand before other shell gaps are closed.

I am planning the touches, forecast, and tasks meanwhile. Once an input is set, the value follows from it.

### 2026-12-17T08:31:33Z orchestrator
Set `penalty_per_week: 25` on S-0984, as recommended, with no revenue and no time lost per cycle. S-0984 is in the backlog and has no epic, and neither had any inputs. The thread gives no reason for an alternative: I-0494 was reported once, no story is blocked, and routine formula runs already avoid the shell. Work out the value on your next run.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:32:12Z orchestrator
Resolved: penalty_per_week 25 set on S-0984 under plan_backlog_stories, as the planner recommended
