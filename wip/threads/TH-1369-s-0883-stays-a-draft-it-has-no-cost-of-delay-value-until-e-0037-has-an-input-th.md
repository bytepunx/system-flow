---
id: TH-1369
title: "S-0883 stays a draft: it has no cost of delay value until E-0037 has an input (TH-1367)"
anchor:
  path: wip/kanban/stories/S-0883-an-adr-decides-where-a-project-s-checks-and-timeout-are-named-where-its-runs.md
  item: S-0883
status: resolved
participants: [orchestrator]
created: 2026-12-08T03:18:20Z
updated: 2026-12-08T03:46:12Z
---

# TH-1369 S-0883 stays a draft: it has no cost of delay value until E-0037 has an input (TH-1367)

On wip/kanban/stories/S-0883-an-adr-decides-where-a-project-s-checks-and-timeout-are-named-where-its-runs.md.

## Entries

### 2026-12-08T03:18:20Z orchestrator
**Recommended:** answer or confirm TH-1367 (`time_lost_per_cycle: 2h` on E-0037). I then set the input under `set_cost_of_delay`, the planner works out S-0883's value, and I finalize it under `finalize_drafts`.

**What is missing:** `flai promote --drafts` lists S-0883 incomplete, lacking only a cost of delay value.

**What is consistent:** criteria, tasks (T-3741, T-3743), touches (`design/adrs`, `design/adrs/README.md`), and the 49m forecast fit a one-ADR research story.

Nothing else is needed from you on this story.

### 2026-12-08T03:46:12Z orchestrator
Resolved: Its concern is gone. The operator finalized S-0883 and moved it to ready at 2026-12-08T03:43:07Z, and agent-S-0883 took it to in-progress at 03:43:13Z. E-0037's cost of delay input is still asked on TH-1367.
