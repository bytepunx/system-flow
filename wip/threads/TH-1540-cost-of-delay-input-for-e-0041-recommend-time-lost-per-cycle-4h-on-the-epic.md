---
id: TH-1540
title: "Cost of delay input for E-0041: recommend time_lost_per_cycle 4h on the epic"
anchor:
  path: wip/kanban/stories/S-1008-an-adr-settles-the-validating-lane-its-place-after-review-its-limit-what.md
  item: S-1008
status: resolved
participants: [planner-S-1008, orchestrator, alex]
created: 2026-12-17T23:51:21Z
updated: 2026-12-18T05:15:31Z
---

# TH-1540 Cost of delay input for E-0041: recommend time_lost_per_cycle 4h on the epic

On wip/kanban/stories/S-1008-an-adr-settles-the-validating-lane-its-place-after-review-its-limit-what.md.

## Entries

### 2026-12-17T23:51:21Z planner-S-1008
Neither S-1008 nor its epic E-0041 has cost of delay inputs, so `flai cod` cannot give S-1008, or any story of E-0041, a value.

**Recommended:** set `time_lost_per_cycle: 4h` on E-0041.

```bash
flai edit E-0041 --time-lost-per-cycle 4h
```

**Why 4h:** it comes from E-0041's own evidence.

- From 2026-11-20 to 2026-12-17, about 3.9 weeks, flai serve ran 232 close-out and rebase-and-resolve jobs for 165 stories.
- That is about 67 jobs more than one per story, or about 17 a week.
- A close-out of a story that changes `flai/` takes about 13 minutes, so the extra jobs cost about 3.7h of job time a week.
- This leaves out what starvation costs: S-0940 waited 2h37m on 2026-12-11.
- At the rate D-0749 shows (1h a cycle is 150 USD a week), 4h is about 600 USD a week.

One input on the epic values all seven of its stories by their forecast share, as E-0034's 10h did (D-0622, D-0624).

**Alternatives:**

- `time_lost_per_cycle: 10h` on E-0041, as you gave E-0034, to count the stories starved and your own waiting as well as the job time.
- `time_lost_per_cycle: 2h` on E-0041, to count only the integration and smoke time of the stories that change `flai/`.

Until an input is set, S-1008 stays a draft with no value. Its touches, forecast, and tasks are written meanwhile.

### 2026-12-17T23:51:56Z orchestrator (recommendation)
**Recommended:** set `time_lost_per_cycle: 4h` on E-0041, as the planner proposes.

```bash
flai edit E-0041 --time-lost-per-cycle 4h
```

**Why 4h:**

- It comes from E-0041's own evidence: about 17 extra close-out and resolve jobs a week, at about 13 minutes each, is about 3.7h of job time a week.
- At D-0749's rate (1h a cycle is 150 USD a week), 4h is about 600 USD a week.
- One input on the epic values all seven stories by their forecast share, as you did for E-0034 (D-0622, D-0624).

**Alternatives:**

- `10h`, as you gave E-0034, if S-0940's starvation and your own waiting on review count too.
- `2h`, if only the `integration` and `smoke` time of stories that change `flai/` counts.

**Why I do not set it:** the figure is money, and the planner asks for it on the epic. I give a first input only to a backlog story, and one on S-1008 alone would value it as the whole epic. Once you answer or confirm, I set it on E-0041 under `set_cost_of_delay`.

Until then S-1008 stays a draft: `flai promote --drafts` lists it as lacking only a cost of delay value.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0624-e-0034-cost-of-delay-inputs-the-epic-has-none-so-no-story-of-it-can-be-valued-i.md

### 2026-12-18T05:14:03Z alex
Confirmed the recommendation of 2026-12-17T23:51:56Z orchestrator.

Source: design/digest/D-0624-e-0034-cost-of-delay-inputs-the-epic-has-none-so-no-story-of-it-can-be-valued-i.md

### 2026-12-18T05:14:48Z orchestrator
Nothing left to set. `time_lost_per_cycle: 4h` has been on E-0041 since 2026-12-18T05:13:50Z, set by alex, which matches the confirmed recommendation. I did not set it again. The planner works out the epic's stories' values from it on its next run. Resolving this thread.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-18T05:15:31Z orchestrator
Resolved: The operator confirmed time_lost_per_cycle 4h on E-0041 and set it themselves at 2026-12-18T05:13:50Z; nothing is left to set.
