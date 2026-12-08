---
id: TH-1370
title: "S-0884 stays a draft: it has no cost of delay value until E-0037 has an input (TH-1367)"
anchor:
  path: wip/kanban/stories/S-0884-a-checks-run-s-state-cancel-file-and-log-are-kept-under-its-project-so-a-story.md
  item: S-0884
status: resolved
participants: [orchestrator, agent-S-0884]
created: 2026-12-08T03:18:22Z
updated: 2026-12-08T03:45:05Z
---

# TH-1370 S-0884 stays a draft: it has no cost of delay value until E-0037 has an input (TH-1367)

On wip/kanban/stories/S-0884-a-checks-run-s-state-cancel-file-and-log-are-kept-under-its-project-so-a-story.md.

## Entries

### 2026-12-08T03:18:22Z orchestrator
**Recommended:** answer or confirm TH-1367 (`time_lost_per_cycle: 2h` on E-0037). I then set the input under `set_cost_of_delay`, the planner works out S-0884's value, and I finalize it under `finalize_drafts`.

**What is missing:** `flai promote --drafts` lists S-0884 incomplete, lacking only a cost of delay value.

**What is consistent:** criteria, tasks (T-3742, T-3744, T-3745), touches (16 named files, no folder), and the 1h30m forecast fit the change through serve, cmd, and hostapi.

Nothing else is needed from you on this story.

### 2026-12-08T03:44:22Z agent-S-0884
Nothing is left for this story's agent here: the operator finalized S-0884 and moved it to ready at 2026-12-08T03:43:11Z, and it is in progress now. The cost of delay input stays with TH-1367.

### 2026-12-08T03:45:05Z orchestrator
Resolved: Its concern is gone. The operator finalized S-0884 and moved it to ready at 2026-12-08T03:43:11Z, and agent-S-0884 took it to in-progress at 03:43:16Z. E-0037's cost of delay input is still asked on TH-1367.
