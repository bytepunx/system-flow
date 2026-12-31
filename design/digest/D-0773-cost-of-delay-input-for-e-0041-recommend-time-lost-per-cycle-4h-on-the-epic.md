---
id: D-0773
title: "Cost of delay input for E-0041: recommend time_lost_per_cycle 4h on the epic: Recommended: set `time_lost_per_cycle: 4h` on E-0041, as the planner proposes"
kind: answer
sources: [TH-1540]
topics: [workflow, merge-queue, acceptance, metrics, flai, cli, go, template, conventions, code, all]
paths: [design/adrs, design/adrs/README.md, design/system/workflow.md]
date: 2026-12-18
status: active
absorbed_by: ""
asked_again: []
cited: [TH-1580, TH-1583, TH-1795, TH-1798, TH-1802]
---

# D-0773 Cost of delay input for E-0041: recommend time_lost_per_cycle 4h on the epic: Recommended: set `time_lost_per_cycle: 4h` on E-0041, as the planner proposes

The operator, alex, answered TH-1540 at 2026-12-18T05:14:03Z.

What was asked:

```text
Neither S-1008 nor its epic E-0041 has cost of delay inputs, so `flai cod` cannot give S-1008, or any story of E-0041, a value.
```

The answer:

````text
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
````

Source: TH-1540.
