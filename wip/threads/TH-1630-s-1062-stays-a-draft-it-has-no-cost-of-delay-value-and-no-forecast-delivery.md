---
id: TH-1630
title: "S-1062 stays a draft: it has no cost of delay value and no forecast delivery"
anchor:
  path: wip/kanban/stories/S-1062-a-thread-whose-question-is-answered-and-carried-out-is-resolved-its-agent.md
  item: S-1062
status: resolved
participants: [orchestrator]
created: 2026-12-24T17:19:44Z
updated: 2026-12-28T19:47:30Z
---

# TH-1630 S-1062 stays a draft: it has no cost of delay value and no forecast delivery

On wip/kanban/stories/S-1062-a-thread-whose-question-is-answered-and-carried-out-is-resolved-its-agent.md.

## Entries

### 2026-12-24T17:19:44Z orchestrator
**Recommended:** answer TH-1627 on E-0045. The planner can then value and date this story, and I will finalize it on its next edit.

`flai promote --drafts` says S-1062 is incomplete. It lacks:

- **A cost of delay value.** Neither S-1062 nor E-0045 has inputs, so `flai cod` refuses. TH-1627 asks for the input. My recommendation there, `time_lost_per_cycle: 3h` on E-0045, waits for you. Once you decide, I set the input under `set_cost_of_delay`, and the planner works out this story's value.
- **A forecast delivery.** The forecast has a duration of 1h15m but no delivery date. The planner sets the date on its next run.

Also inconsistent, to fix before it is finalized:

- The touches name `template/design/conventions/work-management.md` and `template/design/conventions/strategic-agents.md`. Neither path exists. The template's copies are under `template/root/design/conventions/`, and the touches name those too. Drop the first two.

The criteria, the tasks, and the rest of the touches fit the goal.

### 2026-12-28T19:47:30Z orchestrator
Resolved: S-1062 now has a value (75 USD a week) and a forecast delivery, and its dead template/design touches are gone, so flai promote --drafts lists it complete.
