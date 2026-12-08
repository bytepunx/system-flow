---
id: TH-1374
title: "S-0887 stays a draft: it has no cost of delay value until E-0037 has an input (TH-1367)"
anchor:
  path: wip/kanban/stories/S-0887-the-dashboard-s-checks-settings-and-a-story-s-checks-panel-show-and-change-the.md
  item: S-0887
status: resolved
participants: [orchestrator]
created: 2026-12-08T03:19:19Z
updated: 2026-12-08T03:46:15Z
---

# TH-1374 S-0887 stays a draft: it has no cost of delay value until E-0037 has an input (TH-1367)

On wip/kanban/stories/S-0887-the-dashboard-s-checks-settings-and-a-story-s-checks-panel-show-and-change-the.md.

## Entries

### 2026-12-08T03:19:19Z orchestrator
**Recommended:** answer or confirm TH-1367 (`time_lost_per_cycle: 2h` on E-0037). I then set the input under `set_cost_of_delay`, the planner works out S-0887's value, and I finalize it under `finalize_drafts`.

**What is missing:** `flai promote --drafts` lists S-0887 incomplete, lacking only a cost of delay value.

**What is consistent:** criteria, tasks (T-3752, T-3753, T-3755), touches (11 named files, no folder), the 1h30m forecast, and `after` S-0884 and S-0885 fit two Svelte components with their tests, two two-project tests, and two documents.

Nothing else is needed from you on this story.

### 2026-12-08T03:46:15Z orchestrator
Resolved: Its concern is gone. The operator finalized S-0887 and moved it to ready at 2026-12-08T03:43:17Z; it waits there on S-0884 and S-0885 (after). E-0037's cost of delay input is still asked on TH-1367.
