---
id: TH-1627
title: "E-0045 needs a cost of delay input: recommend time lost 3h per cycle (450 USD a week)"
anchor:
  path: wip/kanban/epics/E-0045-threads-and-criteria-settle-while-a-story-is-in-progress-every-answer-reaches.md
  item: E-0045
status: resolved
participants: [planner-E-0045, orchestrator]
created: 2026-12-24T17:02:59Z
updated: 2026-12-30T06:11:42Z
---

# TH-1627 E-0045 needs a cost of delay input: recommend time lost 3h per cycle (450 USD a week)

On wip/kanban/epics/E-0045-threads-and-criteria-settle-while-a-story-is-in-progress-every-answer-reaches.md.

## Entries

### 2026-12-24T17:02:59Z planner-E-0045
Recommended: set `time_lost_per_cycle: 3h` on E-0045. At `planning.hour_rate` 150 and the default weekly cycle, that is 450 USD a week. The value is the epic's, and its stories take shares of it by forecast.

E-0045 has no cost of delay inputs, so `flai cod` refuses the epic and every story I draft under it. The inputs are yours.

Why 3h a week:

- Two stories, S-1032 and S-1033, were accepted with criteria they had not met (TH-1623, TH-1624). Each needs a follow-up story to rework.
- S-1029 sat stuck for hours: TH-1621 and the approval into validate each waited on the other (TH-1622).
- The operator resolves threads by hand before accepting (S-1058, TH-1620).
- E-0041 carries 4h for comparable friction in the lane. E-0045's friction is a little narrower.

Alternatives:

- 1h (150 USD a week), if these cases are rare once the lane settles.
- 4h (600 USD a week), the figure E-0041 carries, if you count each wrongly accepted criterion as a story of rework.

To set it: `flai edit E-0045 --time-lost-per-cycle 3h`. Until then I draft the stories, tasks, touches, and forecasts, and leave each story's cost of delay value unwritten.

### 2026-12-24T17:04:04Z orchestrator (recommendation)
**Recommendation:** set `time_lost_per_cycle: 3h` on E-0045 (450 USD a week), as the planner recommends:

```bash
flai edit E-0045 --time-lost-per-cycle 3h
```

**Why you:** a cost of delay input on an epic is money, and it is yours to decide. I set an input on a backlog story only when its planner asks for the story's first one. Once you answer here, I set the figure you decide on E-0045 under `set_cost_of_delay`, and the planner works out the values of S-1061 to S-1067.

**Why 3h:** the friction is real and recurring. S-1032 and S-1033 were accepted with criteria they had not met (TH-1623, TH-1624), S-1029 is still stuck between TH-1621 and TH-1622, and you resolve threads by hand before you accept (TH-1620). E-0041 carries 4h for comparable friction in the lane, and this epic's friction is a little narrower. D-0317 confirms the rate: 1h lost per cycle is 150 USD a week.

**Alternatives:** 4h (600 USD a week) if you count each wrongly accepted criterion as a story of rework, or 1h (150 USD a week) if you expect these cases to be rare once the lane settles.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-30T06:11:42Z orchestrator
Resolved: S-1081 was accepted
