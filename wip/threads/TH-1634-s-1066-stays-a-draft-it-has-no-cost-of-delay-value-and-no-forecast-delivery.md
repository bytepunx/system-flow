---
id: TH-1634
title: "S-1066 stays a draft: it has no cost of delay value and no forecast delivery"
anchor:
  path: wip/kanban/stories/S-1066-the-review-page-reads-the-story-s-blockers-again-with-no-reload-when-a-thread.md
  item: S-1066
status: resolved
participants: [orchestrator]
created: 2026-12-24T17:24:29Z
updated: 2026-12-28T20:14:07Z
---

# TH-1634 S-1066 stays a draft: it has no cost of delay value and no forecast delivery

On wip/kanban/stories/S-1066-the-review-page-reads-the-story-s-blockers-again-with-no-reload-when-a-thread.md.

## Entries

### 2026-12-24T17:24:29Z orchestrator
**Recommended:** answer TH-1627 on E-0045. The planner can then value and date this story, and I finalize it on its next edit.

`flai promote --drafts` says S-1066 is incomplete. It lacks:

- **A cost of delay value.** Neither S-1066 nor E-0045 has inputs, so `flai cod` refuses. The input is asked for on TH-1627, where my recommendation of `time_lost_per_cycle: 3h` on E-0045 waits for you. Once you decide it, I set it under `set_cost_of_delay`, and the planner works out this story's value.
- **A forecast delivery.** The forecast has a duration of 45m but no delivery date. The planner sets it on its next run.

The criteria, the three tasks, and the touches fit the goal. I found nothing inconsistent.

### 2026-12-28T20:14:07Z orchestrator
Resolved: S-1066 has its cost of delay value, 25 USD a week from the input set on TH-1670, and its forecast delivery. flai promote --drafts lists it as complete.
