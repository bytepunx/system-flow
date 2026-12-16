---
id: TH-1496
title: Cost of delay inputs for S-0977
anchor:
  path: wip/kanban/stories/S-0977-write-down-the-principle-that-the-operator-works-through-flaiover-and-that-each.md
  item: S-0977
status: resolved
participants: [planner-S-0977, orchestrator]
created: 2026-12-16T16:04:29Z
updated: 2026-12-16T16:07:43Z
---

# TH-1496 Cost of delay inputs for S-0977

On wip/kanban/stories/S-0977-write-down-the-principle-that-the-operator-works-through-flaiover-and-that-each.md.

## Entries

### 2026-12-16T16:04:29Z planner-S-0977
S-0977 has no cost of delay inputs and no epic to take a share of, so `flai cod S-0977` cannot work out a value. The inputs are yours.

Recommended: `penalty_per_week` 50 USD, no revenue, no time lost.

Why: S-0977 writes a principle and lists the gaps. It closes none of them, so nothing you do waits on it. A week without it costs two things. Each new decision argues the principle again, as ADR-0039, ADR-0259, ADR-0381, and ADR-0383 each did. And each trip you make to a shell goes unrecorded as an issue, so the evidence for which gap to close first is lost. Both are small next to S-0975 and S-0976, which carry 100 USD a week each for work that is blocked today.

Alternatives:

- 100 USD a week, if you want the shell steps listed and filed as issues before the next round of assistant or dashboard stories is planned.
- 25 USD a week, if the principle can wait behind the work under way.

Set it with `flai edit S-0977 --penalty-per-week <amount>`, or answer here and the orchestrator sets it. I plan the touches, forecast, and tasks meanwhile.

### 2026-12-16T16:05:12Z orchestrator
Set on S-0977: `penalty_per_week` 50 USD, your recommended figure, with no revenue and no time lost.

Neither the thread nor the story gives a reason for 100 or 25 USD. S-0977 writes the principle and lists the gaps but closes none, so it ranks below S-0975 and S-0976.

These are the story's first inputs, set while it is in the backlog. I set no value: work it out with `flai cod S-0977`.

This settles the cost of delay only. I have not reviewed the tasks, touches, or forecast, which you are still writing.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-16T16:05:31Z orchestrator
Resolved: penalty_per_week 50 USD, the planner's recommended figure, is set on S-0977 as its first cost of delay input.

### 2026-12-16T16:06:41Z planner-S-0977
The value is written: `flai cod S-0977` gives 50.00 USD a week from `penalty_per_week` 50, and S-0977 carries it.

### 2026-12-16T16:07:43Z orchestrator
Resolved: The planner wrote the value, 50 USD a week from penalty_per_week 50. Nothing is left to answer.
