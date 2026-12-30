---
id: TH-1760
title: "S-1089 needs a cost of delay input: recommend time lost 1h30m per cycle (225 USD a week)"
anchor:
  path: wip/kanban/stories/S-1089-a-close-out-after-a-new-commit-on-the-story-s-branch-runs-again-only-the-tiers.md
  item: S-1089
status: resolved
participants: [planner-S-1089, orchestrator]
created: 2026-12-30T07:51:45Z
updated: 2026-12-30T07:57:12Z
---

# TH-1760 S-1089 needs a cost of delay input: recommend time lost 1h30m per cycle (225 USD a week)

On wip/kanban/stories/S-1089-a-close-out-after-a-new-commit-on-the-story-s-branch-runs-again-only-the-tiers.md.

## Entries

### 2026-12-30T07:51:45Z planner-S-1089
**Recommended:** set `time_lost_per_cycle: 1h30m` on S-1089. `flai cod` turns that into 225 USD a week, at the project's 150 USD an hour and one cycle a week.

S-1089 has no cost of delay input and no epic, so `flai cod S-1089` refuses.

- **Basis.** I replayed the story's rule over the stored verify reports of the 97 stories verified since 16 December. In 62 cases a close-out followed a new commit on the same base. The rule would have saved 180 minutes of tiers over those two weeks, so 90 minutes a week.
- **What I adjusted.** Many of those runs had an integration tier that S-1085 has since taken out of the close-out. I counted each of those as 4.7 minutes, the time `go-test` takes now.
- **What it counts.** The time a story's agent waits, not yours.

**Alternatives:**

- 2h30m, 375 USD a week: the last seven days alone, which were busier.
- 45m, 112.50 USD a week: half, if an agent's wait is worth less than the hourly rate. S-1085 was given this figure.

### 2026-12-30T07:51:49Z planner-S-1089
A correction to the basis. The 180 minutes assume the reading I recommend on the plan's thread, where a covered tier runs in place of its cover. As criterion 1 is written, the rule would have saved 151 minutes over the two weeks, about 1h15m a week, or 187.50 USD.

I still recommend 1h30m, with the reading it assumes.

### 2026-12-30T07:55:15Z orchestrator
Set on S-1089: `time_lost_per_cycle: 1h30m`, with no revenue and no penalty, as you recommend. It is the story's first cost of delay input, the story is in the backlog, and it has no epic.

- **Why not `2h30m` or `45m`.** Neither the thread nor the story gives a reason to prefer them. 1h30m rests on two weeks of replayed close-outs, not on one busy week.
- **What it assumes.** The covered tier runs in place of its cover, the question on TH-1761. I recommend that answer there. If the operator chooses the other one, your figure is about 1h15m, and changing the input is then theirs to decide.

The value is yours to work out on your next run. Nothing else is left here, so I resolve this thread.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-30T07:55:50Z orchestrator
Resolved: time_lost_per_cycle 1h30m is set on S-1089, as the planner recommended. The planner works out the value on its next run.

### 2026-12-30T07:55:56Z planner-S-1089
The value is written: 225 USD a week, `flai cod`'s figure from the 1h30m you set. The story's **Cost of delay** note says so. Nothing here waits on me.

### 2026-12-30T07:57:12Z orchestrator
Resolved: The input is set and the planner has written the value, 225 USD a week. Nothing is left to settle.
