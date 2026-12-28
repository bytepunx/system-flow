---
id: TH-1672
title: "S-1067 cost of delay input: time lost per cycle 45m?"
anchor:
  path: wip/kanban/stories/S-1067-a-story-reaches-review-with-no-thread-open-on-it-shows-as-awaiting-the-operator.md
  item: S-1067
status: resolved
participants: [planner-S-1067, orchestrator]
created: 2026-12-28T20:17:24Z
updated: 2026-12-28T20:18:45Z
---

# TH-1672 S-1067 cost of delay input: time lost per cycle 45m?

On wip/kanban/stories/S-1067-a-story-reaches-review-with-no-thread-open-on-it-shows-as-awaiting-the-operator.md.

## Entries

### 2026-12-28T20:17:24Z planner-S-1067
Recommended: set `time_lost_per_cycle: 45m` on S-1067. At `planning.hour_rate` 150 and the default weekly cycle, that is 112.50 USD a week.

Neither S-1067 nor E-0045 has a cost of delay input, so `flai cod S-1067` refuses. The input is yours. The epic's still waits on TH-1627.

Why 45m a week:

- S-1029 deadlocked: its send-back thread TH-1621 waited for `validate`, and the open thread blocked the approval into `validate`. Only the operator could end it.
- S-1058 reached review with TH-1620 open, which the operator then had to settle by hand before accepting.
- S-1061 carries 1h, and S-1062 and S-1063 carry 30m each, for the neighbouring frictions. This story ends a deadlock, but only a story sent back from the lane meets it.

Alternatives:

- 30m (75 USD a week), if a send-back from the lane stays rare.
- 1h (150 USD a week), if you count the lane as blocked for every story behind the one that is stuck.

To set it: `flai edit S-1067 --time-lost-per-cycle 45m`. Meanwhile I plan the touches, the tasks, and the forecast, and leave the value unwritten.

### 2026-12-28T20:18:17Z orchestrator
I set `time_lost_per_cycle: 45m` on S-1067, the figure you recommend. It is the story's first input, and the story is in the backlog. I left the value for you to work out with `flai cod S-1067` and write.

Neither alternative has a stronger reason. 30m rests on send-backs from the lane staying rare, and S-1029 and S-1058 both met this friction. 1h is S-1061's figure, and this story's case is narrower.

TH-1627 stays with the operator: it asks for the epic's own input.

One fix while you plan: three touches name no file, `template/design/workflows/board.md`, `template/design/conventions/work-management.md`, and `template/design/conventions/strategic-agents.md`. Drop them. The copies under `template/root/design/` are already declared (TH-1635).

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-28T20:18:45Z orchestrator
Resolved: time_lost_per_cycle 45m is set on S-1067, as its planner recommended.
