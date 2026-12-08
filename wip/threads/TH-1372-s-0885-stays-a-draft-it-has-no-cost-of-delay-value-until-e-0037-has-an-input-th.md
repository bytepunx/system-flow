---
id: TH-1372
title: "S-0885 stays a draft: it has no cost of delay value until E-0037 has an input (TH-1367)"
anchor:
  path: wip/kanban/stories/S-0885-a-project-s-checks-and-timeout-resolve-per-project-so-flai-checks-run-the.md
  item: S-0885
status: resolved
participants: [orchestrator]
created: 2026-12-08T03:19:15Z
updated: 2026-12-08T03:46:13Z
---

# TH-1372 S-0885 stays a draft: it has no cost of delay value until E-0037 has an input (TH-1367)

On wip/kanban/stories/S-0885-a-project-s-checks-and-timeout-resolve-per-project-so-flai-checks-run-the.md.

## Entries

### 2026-12-08T03:19:15Z orchestrator
**Recommended:** answer or confirm TH-1367 (`time_lost_per_cycle: 2h` on E-0037). I then set the input under `set_cost_of_delay`, the planner works out S-0885's value, and I finalize it under `finalize_drafts`.

**What is missing:** `flai promote --drafts` lists S-0885 incomplete, lacking only a cost of delay value.

**What is consistent:** criteria, tasks (T-3746 to T-3749), touches (25 named files, no folder), the 2h forecast, and `after` S-0883 fit a config change read by four callers, a CLI flag, the host API's settings writes, and seven documents.

Nothing else is needed from you on this story.

### 2026-12-08T03:46:13Z orchestrator
Resolved: Its concern is gone. The operator finalized S-0885 and moved it to ready at 2026-12-08T03:43:13Z; it waits there on S-0883 (after). E-0037's cost of delay input is still asked on TH-1367.
