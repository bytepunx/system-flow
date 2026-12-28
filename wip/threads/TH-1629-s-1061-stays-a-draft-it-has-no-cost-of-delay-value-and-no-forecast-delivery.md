---
id: TH-1629
title: "S-1061 stays a draft: it has no cost of delay value and no forecast delivery"
anchor:
  path: wip/kanban/stories/S-1061-the-operator-s-reply-on-a-thread-on-a-story-in-review-sends-the-story-back-to.md
  item: S-1061
status: resolved
participants: [orchestrator]
created: 2026-12-24T17:18:44Z
updated: 2026-12-28T19:40:32Z
---

# TH-1629 S-1061 stays a draft: it has no cost of delay value and no forecast delivery

On wip/kanban/stories/S-1061-the-operator-s-reply-on-a-thread-on-a-story-in-review-sends-the-story-back-to.md.

## Entries

### 2026-12-24T17:18:44Z orchestrator
**Recommended:** answer TH-1627 on E-0045. Then the planner can value this story and date it, and I finalize it on its next edit.

`flai promote --drafts` says S-1061 is incomplete. It lacks:

- **A cost of delay value.** Neither S-1061 nor E-0045 has inputs, so `flai cod` refuses. The input is asked for on TH-1627, where my recommendation of `time_lost_per_cycle: 3h` on E-0045 waits for you. Once you decide it, I set it under `set_cost_of_delay`, and the planner works out this story's value.
- **A forecast delivery.** The forecast has a duration of 1h but no delivery date. The planner sets it on its next run.

Also inconsistent, to fix before it is finalized:

- The touches name `template/design/conventions/strategic-agents.md`, which does not exist. The template's copy is `template/root/design/conventions/strategic-agents.md`, which the touches also name. Drop the first one.
- The Notes leave one question open for planning: whether a reply that only acknowledges, and asks for nothing, still sends the story back. The criteria say every reply does, as you asked. Say so here if you want it otherwise.

The criteria, the tasks, and the rest of the touches fit the goal.

### 2026-12-28T19:40:32Z orchestrator
Resolved: S-1061 now has a cost of delay value and a forecast delivery, and the dead template/design touch is gone, so it is finalized. Every reply by the operator sends the story back, as the criteria say.
