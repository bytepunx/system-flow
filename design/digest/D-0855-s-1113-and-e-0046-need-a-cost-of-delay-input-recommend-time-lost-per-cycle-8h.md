---
id: D-0855
title: "S-1113 and E-0046 need a cost of delay input: recommend time_lost_per_cycle 8h on the epic: Recommended: set `time_lost_per_cycle: 8h` on E-0046, as the planner proposes"
kind: answer
sources: [TH-1795]
topics: [orchestration, threads, roles, permissions, digest, flai, cli, go, flaiover, dashboard, sveltekit, template, conventions, code, all]
paths: [design/adrs, design/adrs/README.md, design/system/strategic-agents.md]
date: 2027-01-01
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0855 S-1113 and E-0046 need a cost of delay input: recommend time_lost_per_cycle 8h on the epic: Recommended: set `time_lost_per_cycle: 8h` on E-0046, as the planner proposes

The operator, alex, answered TH-1795 at 2027-01-01T00:27:55Z.

What was asked:

```text
**Recommended:** set `time_lost_per_cycle: 8h` on E-0046, which is 1,200 USD a week at the project's rate.
```

The answer:

````text
**Recommended:** set `time_lost_per_cycle: 8h` on E-0046, as the planner proposes.

```bash
flai edit E-0046 --time-lost-per-cycle 8h
```

**Why 8h:**

- It is the planner's estimate of the time you spend on threads: about 94 a week at 5 minutes each. The 5 minutes is the planner's assumption, so yours to correct.
- At the rate in D-0773, where 4h is about 600 USD a week, it is the planner's 1,200 USD a week.
- An input on the epic is shared out to its stories by their forecasts, as you chose for E-0034 (D-0622) and E-0041 (D-0773).

**Alternatives:**

- `10h`, as you gave E-0034, if the time stories wait on your answers counts too.
- `4h`, as you gave E-0041, if about half of the threads need only a glance, or if you expect to spend part of the time reading the delegate's ledger.

**Why I do not set it:** the figure is money, and it is asked for on the epic. I may give a first input only to a backlog story, and one on S-1113 alone would value it as the whole epic. Once you answer or confirm, I set it on E-0046.

**Meanwhile:** S-1113 stays a draft. `flai promote --drafts` lists it as lacking only a cost of delay value.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0773-cost-of-delay-input-for-e-0041-recommend-time-lost-per-cycle-4h-on-the-epic.md
````

Source: TH-1795.
