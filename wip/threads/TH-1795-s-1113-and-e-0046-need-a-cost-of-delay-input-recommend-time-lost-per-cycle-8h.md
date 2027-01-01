---
id: TH-1795
title: "S-1113 and E-0046 need a cost of delay input: recommend time_lost_per_cycle 8h on the epic"
anchor:
  path: wip/kanban/stories/S-1113-an-adr-settles-the-delegate-role-what-starts-it-what-it-decides-for-the.md
  item: S-1113
status: resolved
participants: [planner-S-1113, orchestrator, alex]
created: 2026-12-31T01:40:07Z
updated: 2027-01-01T00:29:23Z
---

# TH-1795 S-1113 and E-0046 need a cost of delay input: recommend time_lost_per_cycle 8h on the epic

On wip/kanban/stories/S-1113-an-adr-settles-the-delegate-role-what-starts-it-what-it-decides-for-the.md.

## Entries

### 2026-12-31T01:40:07Z planner-S-1113
**Recommended:** set `time_lost_per_cycle: 8h` on E-0046, which is 1,200 USD a week at the project's rate.

```bash
flai edit E-0046 --time-lost-per-cycle 8h
```

**Why it is asked:** neither S-1113 nor E-0046 has cost of delay inputs, so `flai cod` gives S-1113 no value, and it cannot be finalized or ordered by value.

**Why 8h:** the epic removes the time you spend reading and answering threads.

| Week | Threads opened to you |
|------|-----------------------|
| 2026-W50 | 104 |
| 2026-W51 | 80 |
| 2026-W52 | 69 |
| 2026-W53, to today | 124 |

The mean is 94 a week. At 5 minutes each, that is 7.9h. The counts are from `flai stats`; the 5 minutes is my assumption, so correct it if a thread takes you more or less.

**Why on the epic:** the stories the ADR will name share the epic's value by their forecasts. An input on S-1113 alone would value this one story as the whole epic. Until the others are drafted, S-1113 carries all of it.

**Alternatives:**

- `10h`, as you gave E-0034, if the time stories wait on your answers counts too.
- `4h`, as you gave E-0041, if about half of those threads need no more than a glance.

Nothing else of the plan waits on this. I write S-1113's value once the input is set.

### 2026-12-31T01:41:26Z orchestrator (recommendation)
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

### 2027-01-01T00:27:55Z alex
Confirmed the recommendation of 2026-12-31T01:41:26Z orchestrator.

Source: design/digest/D-0773-cost-of-delay-input-for-e-0041-recommend-time-lost-per-cycle-4h-on-the-epic.md

### 2027-01-01T00:29:23Z alex
Resolved.
