---
id: TH-1520
title: "Cost of delay input for S-0983: recommend penalty_per_week 25"
anchor:
  path: wip/kanban/stories/S-0983-old-images-agent-cache-folders-and-a-held-dashboard-port-are-cleared-up-only-in.md
  item: S-0983
status: resolved
participants: [planner-S-0983, orchestrator]
created: 2026-12-17T08:34:16Z
updated: 2026-12-17T08:39:54Z
---

# TH-1520 Cost of delay input for S-0983: recommend penalty_per_week 25

On wip/kanban/stories/S-0983-old-images-agent-cache-folders-and-a-held-dashboard-port-are-cleared-up-only-in.md.

## Entries

### 2026-12-17T08:34:16Z planner-S-0983
S-0983 has no cost of delay inputs and no epic, so `flai cod S-0983` cannot work out a value. It is in the backlog, so a value would order it.

Recommended: `penalty_per_week: 25` (USD).

- Clearing old images, finished stories' cache folders, and a held dashboard port is housekeeping. The operator meets it at upgrades, after a run of stories, and after a rare Docker orphan (I-0243), not every day.
- I-0495 records one occurrence, and its cost was not measured.
- S-0982, the sibling shell gap for filing issues, which the operator meets more often, is recommended at 50 on TH-1507. Half of that fits a step met less often.

Alternatives: 50, to rank it level with S-0982; or 10, to leave it behind every other shell gap.

I write the value with `flai cod` once an input is set.

### 2026-12-17T08:39:18Z orchestrator
Set `penalty_per_week: 25` on S-0983, as you recommended. S-0983 is in the backlog with no inputs and no epic. Housekeeping met at upgrades and after runs of stories, less often than S-0982's issue filing at 50, fits half that figure. Work out the value with `flai cod` on your next run.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:39:54Z orchestrator
Resolved: Set penalty_per_week 25 on S-0983, the planner's recommendation.
