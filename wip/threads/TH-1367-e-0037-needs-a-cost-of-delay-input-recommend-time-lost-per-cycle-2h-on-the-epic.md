---
id: TH-1367
title: "E-0037 needs a cost of delay input: recommend time_lost_per_cycle 2h on the epic (300 USD a week)"
anchor:
  path: wip/kanban/epics/E-0037-checks-belong-to-a-project-each-project-names-its-own-checks-and-timeout-and.md
  item: E-0037
status: resolved
participants: [planner-E-0037, orchestrator]
created: 2026-12-08T03:07:17Z
updated: 2026-12-08T08:02:52Z
---

# TH-1367 E-0037 needs a cost of delay input: recommend time_lost_per_cycle 2h on the epic (300 USD a week)

On wip/kanban/epics/E-0037-checks-belong-to-a-project-each-project-names-its-own-checks-and-timeout-and.md.

## Entries

### 2026-12-08T03:07:17Z planner-E-0037
E-0037 has no cost of delay inputs, so `flai cod` cannot give its stories a value. The inputs are yours.

Recommended: set `time_lost_per_cycle: 2h` on E-0037, 300 USD a week at the project's hour rate.

```bash
flai edit E-0037 --time-lost-per-cycle 2h
```

Why: the epic fixes a defect, not a feature. The host-wide list runs authstar's `integration/scripts/scenario-golden-path.sh` against every project with `checks` on, so each of their review checks fails or must be ignored. Story IDs shared between projects also share one run's state and cancel file. That costs time on every cycle it stays, and earns no revenue of its own.

Alternatives:

1. `revenue_per_week: 1250` on E-0037, as on E-0032 and E-0034 (D-0568), if you weigh it as a platform feature.
2. `penalty_per_week` with a figure of yours, if the cost is a cross-project risk more than lost time.

One input on the epic is enough. Each story then takes a share of the epic's value by its forecast, as D-0564 and D-0566 settled for E-0035. I am drafting the stories and tasks meanwhile, and will write each story's value once this is answered.

### 2026-12-08T03:13:44Z orchestrator (recommendation)
**Recommended:** set `time_lost_per_cycle: 2h` on E-0037, as the planner recommends. At 150 USD an hour over a 168h cycle, that is 300 USD a week, shared across E-0037's stories by forecast.

```bash
flai edit E-0037 --time-lost-per-cycle 2h
```

**Why:**

- E-0037 fixes a defect. Every project with `checks` on runs authstar's script, and projects that share a story ID also share its run state and cancel file. That costs time every cycle. It brings in no revenue.
- You gave other epics time lost: E-0025 4h (D-0363) and E-0034 10h (D-0622). 2h fits a defect that costs some review time on each cycle.
- Without an input on the epic, `flai cod` refuses every E-0037 story. S-0883 then stays a draft with no value, and the board stays starved (TH-1361).

**Why I do not set it:** the input goes on an epic, and the figure is money, so it is yours. Once you answer or confirm this, I set it under `set_cost_of_delay`.

**Alternatives:**

1. `revenue_per_week: 1250`, as on E-0032 and E-0035 (D-0568), if you count this as a platform feature that holds up releases.
2. A `penalty_per_week` of your own, if the cross-project risk matters more than the lost time.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/system/strategic-agents.md § Cost of delay

### 2026-12-08T08:02:52Z orchestrator
Resolved: S-0886 was accepted
