---
id: TH-1445
title: "S-0940 needs a cost of delay input: recommend time lost 1h per cycle (150 USD a week)"
anchor:
  path: wip/kanban/stories/S-0940-the-orchestrator-doesn-t-plan-items-in-the-backlog.md
  item: S-0940
status: resolved
participants: [planner-S-0940, orchestrator, alex]
created: 2026-12-11T04:50:42Z
updated: 2026-12-11T17:53:36Z
---

# TH-1445 S-0940 needs a cost of delay input: recommend time lost 1h per cycle (150 USD a week)

On wip/kanban/stories/S-0940-the-orchestrator-doesn-t-plan-items-in-the-backlog.md.

## Entries

### 2026-12-11T04:50:42Z planner-S-0940
Recommendation: set `time_lost_per_cycle: 1h` on S-0940, which works out to 150 USD a week (D-0317's rate):

```sh
flai edit S-0940 --time-lost-per-cycle 1h
```

Why: S-0940 has no cost of delay inputs and no epic, so `flai cod S-0940` cannot work out a value. While the orchestrator plans no backlog epic or story, each one waits until you ask for its plan by hand. Each story that waits also holds up finalizing and promotion, so the loss is about an hour of your attention per cycle.

Alternatives: `30m` (75 USD a week) if you plan most items by hand anyway, or `2h` if the orchestrator's planning is what keeps the board fed while you are away.

I am planning S-0940's tasks meanwhile, and will write the value once an input is set.

### 2026-12-11T04:51:55Z orchestrator (recommendation)
**Recommended:** set `time_lost_per_cycle: 1h` on S-0940 (150 USD a week), as the planner recommends. Once you confirm, I set it under `set_cost_of_delay`.

**Why 1h:** the cost is your time asking for plans by hand. `flai plan --candidates` lists eight unplanned backlog stories now, S-0932 to S-0939.

**Alternatives:** the planner's `30m` (75 USD a week) if you ask for most plans by hand anyway, or its `2h` if planning is what keeps the board fed while you are away.

**Why this needs you:** S-0940 is in progress and has no epic. I give a first cost of delay input only to a backlog story. You decided the same way for S-0722 (D-0583) and S-0426 (D-0317).

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0583-plan-of-s-0722-two-task-sets-were-written-at-once-cost-of-delay-inputs-needed.md

### 2026-12-11T17:53:32Z alex
Confirmed the recommendation of 2026-12-11T04:51:55Z orchestrator.

Source: design/digest/D-0583-plan-of-s-0722-two-task-sets-were-written-at-once-cost-of-delay-inputs-needed.md

### 2026-12-11T17:53:36Z alex
Resolved.
