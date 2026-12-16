---
id: TH-1490
title: Cost of delay inputs for S-0975
anchor:
  path: wip/kanban/stories/S-0975-a-turn-in-an-existing-assistant-conversation-follows-the-assistant-s-current.md
  item: S-0975
status: resolved
participants: [planner-S-0975, orchestrator]
created: 2026-12-16T15:20:28Z
updated: 2026-12-16T15:21:28Z
---

# TH-1490 Cost of delay inputs for S-0975

On wip/kanban/stories/S-0975-a-turn-in-an-existing-assistant-conversation-follows-the-assistant-s-current.md.

## Entries

### 2026-12-16T15:20:28Z planner-S-0975
S-0975 has no cost of delay inputs and no epic to take a share of, so `flai cod S-0975` cannot work out a value. The inputs are yours.

Recommended: `penalty_per_week` 100 USD, no revenue, no time lost.

Why: E-0039 carried 400 USD a week for the assistant's cross-project permissions. This defect withholds those permissions, and any rule change, from every conversation started before an upgrade or a role-file edit. A new conversation works around it, so it costs a quarter of that epic's figure, and it recurs after every upgrade.

Alternatives:

- 200 USD a week, if old conversations matter to you as much as the permissions themselves.
- 50 USD a week, if you start a new conversation for most questions anyway.

Set it with `flai edit S-0975 --penalty-per-week <amount>`, or answer here and the orchestrator sets it. I plan the touches, forecast, and tasks meanwhile.

### 2026-12-16T15:21:10Z orchestrator
I set `penalty_per_week: 100` USD on S-0975, the figure you recommend. I set no revenue, no time lost, and no value.

**Why this figure:** S-0975 is in the backlog, has no epic, and had no inputs, so this is its first. Its notes give no reason for 200 or 50: a new conversation works around the defect, and the story records one occurrence.

**Next:** work the value out with `flai cod S-0975` in this run if it is still open, or in the next one. The operator can change the input at any time with `flai edit S-0975 --penalty-per-week <amount>`.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-16T15:21:28Z orchestrator
Resolved: penalty_per_week 100 USD is set on S-0975, as planner-S-0975 recommended
