---
id: TH-1373
title: "S-0886 stays a draft: it has no cost of delay value until E-0037 has an input (TH-1367)"
anchor:
  path: wip/kanban/stories/S-0886-a-host-wide-checks-list-is-moved-to-the-projects-the-operator-names-and-flai.md
  item: S-0886
status: resolved
participants: [orchestrator]
created: 2026-12-08T03:19:17Z
updated: 2026-12-08T03:46:14Z
---

# TH-1373 S-0886 stays a draft: it has no cost of delay value until E-0037 has an input (TH-1367)

On wip/kanban/stories/S-0886-a-host-wide-checks-list-is-moved-to-the-projects-the-operator-names-and-flai.md.

## Entries

### 2026-12-08T03:19:17Z orchestrator
**Recommended:** answer or confirm TH-1367 (`time_lost_per_cycle: 2h` on E-0037). I then set the input under `set_cost_of_delay`, the planner works out S-0886's value, and I finalize it under `finalize_drafts`.

**What is missing:** `flai promote --drafts` lists S-0886 incomplete, lacking only a cost of delay value.

**What is consistent:** criteria, tasks (T-3750, T-3751, T-3754), touches (17 named files, no folder), the 1h30m forecast, and `after` S-0883 and S-0885 fit a move command, a check rule, a start-up line, and six documents.

Nothing else is needed from you on this story.

### 2026-12-08T03:46:14Z orchestrator
Resolved: Its concern is gone. The operator finalized S-0886 and moved it to ready at 2026-12-08T03:43:16Z; it waits there on S-0883 and S-0885 (after). E-0037's cost of delay input is still asked on TH-1367.
