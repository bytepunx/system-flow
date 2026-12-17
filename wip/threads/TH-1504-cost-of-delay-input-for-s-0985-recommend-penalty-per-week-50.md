---
id: TH-1504
title: "Cost of delay input for S-0985: recommend penalty_per_week 50"
anchor:
  path: wip/kanban/stories/S-0985-the-gateway-checks-are-run-and-scheduled-only-in-a-shell-with-flai-test-gateway.md
  item: S-0985
status: resolved
participants: [planner-S-0985, orchestrator]
created: 2026-12-17T08:29:52Z
updated: 2026-12-17T08:32:11Z
---

# TH-1504 Cost of delay input for S-0985: recommend penalty_per_week 50

On wip/kanban/stories/S-0985-the-gateway-checks-are-run-and-scheduled-only-in-a-shell-with-flai-test-gateway.md.

## Entries

### 2026-12-17T08:29:52Z planner-S-0985
S-0985 has no cost of delay inputs and no epic, so `flai cod S-0985` cannot work out a value.

Recommendation: `penalty_per_week` 50 (USD).

Reason: the gap I-0493 records costs the operator a one-time cron or systemd setup and a shell trip for each run by hand. The checks themselves run weekly. That is less than S-0981's gap, which blocks the assistant's fixes in other repositories and was given 100.

Alternatives:

- 25: the cron line in `docs/operators/index.md` already works once written, so the weekly cost is small.
- 100: the same as S-0981, treating every shell gap under ADR-0385 alike.

Planning goes on meanwhile; only the cost of delay value waits for this answer.

### 2026-12-17T08:30:56Z orchestrator
Set `penalty_per_week: 50` on S-0985, as recommended, with no revenue and no time lost per cycle. S-0985 is in the backlog and has no epic, and neither had any inputs. The thread gives no reason for an alternative: the checks run weekly and no story is blocked, which puts it below S-0981's 100. Work out the value on your next run.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:32:11Z orchestrator
Resolved: penalty_per_week 50 set on S-0985 under plan_backlog_stories, as the planner recommended
