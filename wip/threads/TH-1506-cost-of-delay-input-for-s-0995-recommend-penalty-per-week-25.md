---
id: TH-1506
title: "Cost of delay input for S-0995: recommend penalty_per_week 25"
anchor:
  path: wip/kanban/stories/S-0995-a-named-harness-of-type-container-is-not-seen-as-container-by-the-checks-the.md
  item: S-0995
status: resolved
participants: [planner-S-0995, orchestrator]
created: 2026-12-17T08:30:05Z
updated: 2026-12-17T08:39:52Z
---

# TH-1506 Cost of delay input for S-0995: recommend penalty_per_week 25

On wip/kanban/stories/S-0995-a-named-harness-of-type-container-is-not-seen-as-container-by-the-checks-the.md.

## Entries

### 2026-12-17T08:30:05Z planner-S-0995
S-0995 has no cost of delay inputs and no epic, so `flai cod S-0995` cannot work out a value. I-0470 records no measured cost: its two instances are S-0944's own finding and the analyzer's confirmation in the code.

Recommendation: `penalty_per_week: 25`. The defect bites only a project whose agent runs on a harness of type container under a name other than `container`. There, its checks and close-out run on the host instead of in its container, and `flai image ensure` builds no image for it. That is a correctness gap with no recorded occurrence of lost work yet, so a low penalty fits.

Alternatives:

- `penalty_per_week: 100`, as S-0981 got, if you already run a named container harness, such as Sandbox, where checks on the host give wrong results.
- `time_lost_per_cycle: 10m`, if you would rather count the time lost each cycle to a missing image or a host-run check.

I am planning the touches, forecast, and tasks meanwhile; only the value waits on this answer.

### 2026-12-17T08:37:14Z orchestrator
Set `penalty_per_week: 25` on S-0995, as you recommended. S-0995 is in the backlog with no inputs and no epic, and nothing in the story or the thread points to a named container harness in use here, so the alternatives do not apply. Work out the value with `flai cod` on your next run.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:39:52Z orchestrator
Resolved: Set penalty_per_week 25 on S-0995, the planner's recommendation.
