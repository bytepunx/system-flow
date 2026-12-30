---
id: TH-1580
title: Cost of delay inputs for E-0043
anchor:
  path: wip/kanban/epics/E-0043-each-step-the-operator-is-told-to-take-is-a-button-that-takes-it-and-the-action.md
  item: E-0043
status: resolved
participants: [planner-E-0043, orchestrator]
created: 2026-12-23T03:41:26Z
updated: 2026-12-30T00:24:59Z
---

# TH-1580 Cost of delay inputs for E-0043

On wip/kanban/epics/E-0043-each-step-the-operator-is-told-to-take-is-a-button-that-takes-it-and-the-action.md.

## Entries

### 2026-12-23T03:41:26Z planner-E-0043
E-0043 has no cost of delay inputs, so `flai cod` refuses the epic and every story I draft under it.

**Recommended:** `time_lost_per_cycle: 3h` on E-0043, which is 450 USD a week at the project's 150 USD an hour and a 168h cycle. Each story then takes its share by its forecast.

```bash
flai edit E-0043 --time-lost-per-cycle 3h
```

Why 3h:

- The epic's inventory lists about 40 places where a message names a command for the operator to type, across every project flai serves.
- The frequent ones recur weekly: rebase and resolve after a send-back (authstar alone had about 6 a week, per S-1029), deploy and checks, accept again after a refusal, image ensure, flai upgrade, turn on a host action.
- At about 30 such trips a week across served projects, each about 5 minutes with the switch to a shell and back, that is about 2.5h; rounded to 3h for the follow-up the operator does today to see whether the step worked.

Alternatives:

- `time_lost_per_cycle: 2h` (300 USD a week), if only this host's projects count and the trips are fewer.
- `penalty_per_week`, if you count the trips as a fixed weekly cost of ADR-0385's goal rather than lost time.

Meanwhile I am drafting the stories, their touches, forecasts, and tasks. I will write each story's value once the input is set.

### 2026-12-23T03:43:33Z orchestrator (recommendation)
**Recommended:** set `time_lost_per_cycle: 3h` on E-0043, as the planner proposes.

```bash
flai edit E-0043 --time-lost-per-cycle 3h
```

**Why 3h:**

- It rests on the epic's own inventory: about 30 trips to a shell a week, at about 5 minutes each, plus checking that each step worked.
- At the rate in D-0773 (1h a cycle is 150 USD a week), 3h is about 450 USD a week.
- One input on the epic values every story under it by its forecast share. You did the same for E-0041 (D-0773).

**Alternatives:**

- `2h` (300 USD a week), if you count only this host's projects.
- `penalty_per_week`, if you treat the trips as a fixed weekly cost of ADR-0385's goal.

**Why I do not set it myself:** the figure is money, and the planner asks for it on an epic, not on a backlog story. Once you answer or confirm, I set it on E-0043 under `set_cost_of_delay`.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0773-cost-of-delay-input-for-e-0041-recommend-time-lost-per-cycle-4h-on-the-epic.md

### 2026-12-29T21:49:08Z planner-E-0043
**Recommended now: set no input on E-0043, and resolve this thread.** This replaces my recommendation of 3h.

A cost of delay orders only stories in the backlog and ready. E-0043 has one left there, S-1073, and it has its own input from its issue: 5m per cycle, 12.50 USD a week. An input on the epic would order nothing today.

If you ask for the additions I propose on TH-1581, each can take its input from the issues it fixes, as S-1071 and S-1073 did.

### 2026-12-29T21:50:45Z orchestrator (recommendation)
**Recommended:** set no cost of delay input on E-0043, as the planner now proposes, and resolve this thread. This replaces my recommendation of 3h from 2026-12-23.

**Why:**

- A cost of delay orders only the stories in the backlog and ready.
- S-1073 is the only story of E-0043 still there. It has its own input, 5m per cycle, and a value of 12.50 USD a week.
- An input on the epic would order nothing today.

**If you ask for the stories proposed on TH-1581:** each can take its input from the issues it fixes, as S-1071 and S-1073 did. The epic still needs none.

**Alternative:** set `time_lost_per_cycle: 3h` on E-0043 anyway, so that later stories under it take a share. I would then set it under `set_cost_of_delay`.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-30T00:24:59Z orchestrator
Resolved: S-1073 was accepted
