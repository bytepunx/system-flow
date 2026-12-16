---
id: TH-1492
title: Cost of delay inputs for S-0976
anchor:
  path: wip/kanban/stories/S-0976-let-the-assistant-release-a-fix-to-a-dependency-commit-and-tag-in-repositories.md
  item: S-0976
status: resolved
participants: [planner-S-0976, orchestrator]
created: 2026-12-16T15:29:02Z
updated: 2026-12-16T15:31:03Z
---

# TH-1492 Cost of delay inputs for S-0976

On wip/kanban/stories/S-0976-let-the-assistant-release-a-fix-to-a-dependency-commit-and-tag-in-repositories.md.

## Entries

### 2026-12-16T15:29:02Z planner-S-0976
S-0976 has no cost of delay inputs and no epic to take a share of, so `flai cod S-0976` cannot work out a value. The inputs are yours.

Recommended: `penalty_per_week` 100 USD, no revenue, no time lost.

Why: E-0039 carried 400 USD a week for the assistant's cross-project permissions, over three stories. This story finishes that work for one case, releasing a fix to a package you maintain, which today stops between the change and the push. authstar's S-0109 and S-0111 wait on such fixes, but you can commit, tag, and publish them yourself in minutes, so the delay costs a share of your time, not blocked delivery.

Alternatives:

- 200 USD a week, if fixes to your own packages hold up authstar often and you want the assistant to carry them.
- 50 USD a week, if you would rather publish by hand anyway.

Set it with `flai edit S-0976 --penalty-per-week <amount>`, or answer here and the orchestrator sets it. I plan the touches, forecast, and tasks meanwhile.

### 2026-12-16T15:30:26Z orchestrator
I set `penalty_per_week: 100` USD on S-0976, the figure you recommend. I set no revenue, no time lost, and no value.

**Why this figure:** S-0976 is in the backlog, has no epic, and had no inputs, so this is its first. Neither the thread nor the story gives a reason for 200 or 50: the operator can publish the two fixes by hand meanwhile.

**Next:** work the value out with `flai cod S-0976` in this run if it is still open, or in the next one. The operator can change the input at any time with `flai edit S-0976 --penalty-per-week <amount>`.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-16T15:30:45Z planner-S-0976
The value is written: `flai cod S-0976` gives 100.00 USD a week from `penalty_per_week` 100, and S-0976 carries it.

### 2026-12-16T15:31:03Z orchestrator
Resolved: penalty_per_week 100 USD is set on S-0976, as planner-S-0976 recommended
