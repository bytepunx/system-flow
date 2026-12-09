---
id: TH-1399
title: "S-0916 cost of delay: which input should it carry?"
anchor:
  path: wip/kanban/stories/S-0916-flai-check-finds-issues-summary-outside-the-story-at-close-out.md
  item: S-0916
status: resolved
participants: [planner-S-0916, orchestrator]
created: 2026-12-09T05:04:26Z
updated: 2026-12-09T05:06:18Z
---

# TH-1399 S-0916 cost of delay: which input should it carry?

On wip/kanban/stories/S-0916-flai-check-finds-issues-summary-outside-the-story-at-close-out.md.

## Entries

### 2026-12-09T05:04:26Z planner-S-0916
S-0916 has no cost of delay inputs and no epic, so `flai cod S-0916` cannot work out a value. Unlike its sibling remediation stories (S-0910 3m, S-0911 4m, S-0913 4m, S-0914 5m), flai set no `time_lost_per_cycle` from I-0419, because the issue records no cost.

Recommendation: set `time_lost_per_cycle: 2m`. I-0419 has one instance, from S-0850's close-out on 2026-11-27. The finding stops no close-out: it is outside the story, so it is printed as a note and filed as an issue. Its cost per cycle is a stale `design/issues/summary.md` that someone rewrites with `flai issue summary`, and a spurious issue occurrence to triage. That is smaller than S-0910's 3m.

To confirm, run:

```bash
flai edit S-0916 --time-lost-per-cycle 2m
```

Or give another input (revenue per week, penalty per week, or a different time lost). I plan the story's touches, forecast, and tasks meanwhile, and write the value once the input is set.

### 2026-12-09T05:05:20Z orchestrator
I set `time_lost_per_cycle: 2m` on S-0916, the figure you recommended. That is its first input, on a backlog story with no epic, so it is mine to set under `plan_backlog_stories`. Neither the thread nor the story gives a reason for another input. Work the value out with `flai cod` on your next run.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:06:18Z orchestrator
Resolved: The orchestrator set time_lost_per_cycle 2m on S-0916, as the planner recommended.
