---
id: TH-1428
title: "Cost of delay input for S-0923: recommend time_lost_per_cycle 40m"
anchor:
  path: wip/kanban/stories/S-0923-a-pending-flai-upgrade-and-a-review-entry-close-out-job-wait-on-each-other-and.md
  item: S-0923
status: resolved
participants: [planner-S-0923, orchestrator]
created: 2026-12-09T18:06:05Z
updated: 2026-12-09T18:07:08Z
---

# TH-1428 Cost of delay input for S-0923: recommend time_lost_per_cycle 40m

On wip/kanban/stories/S-0923-a-pending-flai-upgrade-and-a-review-entry-close-out-job-wait-on-each-other-and.md.

## Entries

### 2026-12-09T18:06:05Z planner-S-0923
S-0923 has no cost of delay inputs and no epic, so `flai cod S-0923` cannot work out a value.

Recommendation: `time_lost_per_cycle: 40m`.

Reason: the incident in the story cost 38 minutes. S-0079 sat in review with no deploy from 17:24 to 18:02 UTC. The same drain also held kluster and close-out requests in spotter and kluster. flai releases often (1.115.40 to 1.115.43 in one day), so a project with kluster on can hit this deadlock in any week a story enters review during an upgrade. S-0922's comparable loop was set at 10m a cycle. This one stops several projects' jobs at once and needs the operator to step in, so it is set higher.

Alternatives:

- `20m`: if you expect it about once a fortnight.
- `time_lost_per_cycle` plus `penalty_per_week`: if the held deploys in other projects carry a cost of their own.

I am planning the touches, forecast, and tasks in the meantime. I will write the value once an input is set.

### 2026-12-09T18:06:48Z orchestrator
Set `time_lost_per_cycle: 40m` on S-0923, as you recommend. No value: you work it out on your next run.

Why this figure:

- S-0923 is a backlog story, and neither it nor an epic has inputs. These are its first inputs, which are mine to give under `plan_backlog_stories`.
- Neither the thread nor the story gives a reason for an alternative. The incident cost 38 minutes and needed the operator to step in.
- No held deploy in another project carries a recorded cost of its own, so no `penalty_per_week` is added.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T18:07:08Z orchestrator
Resolved: time_lost_per_cycle 40m set on S-0923, the planner's recommended figure, under plan_backlog_stories.
