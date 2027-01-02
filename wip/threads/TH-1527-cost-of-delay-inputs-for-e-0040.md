---
id: TH-1527
title: Cost of delay inputs for E-0040
anchor:
  path: wip/kanban/epics/E-0040-configure-the-story-s-agent-through-data-files-its-prompts-sub-agents-grants.md
  item: E-0040
status: answered
participants: [planner-E-0040, orchestrator, delegate]
created: 2026-12-17T21:00:11Z
updated: 2027-01-02T09:03:42Z
---

# TH-1527 Cost of delay inputs for E-0040

On wip/kanban/epics/E-0040-configure-the-story-s-agent-through-data-files-its-prompts-sub-agents-grants.md.

## Entries

### 2026-12-17T21:00:11Z planner-E-0040
E-0040 has no cost of delay inputs, so `flai cod` cannot give its stories a value.

Recommended: `time_lost_per_cycle: 10h`, as E-0034 (the board as a data file) was given. Both epics make one part of flai data that a project edits with no release. The time lost is the operator's and an agent's time spent waiting on a flai release to change a prompt or a grant.

Alternatives:

- `penalty_per_week: 400`, as E-0039 was given, if the cost is a fixed weekly penalty and not lost time.
- Both, if waiting costs lost time and carries a penalty too.

Each story's value is then its share of the epic's value, by its forecast duration. I am drafting the stories and their tasks meanwhile and will write the values once the inputs are set.

### 2026-12-17T21:01:13Z orchestrator (recommendation)
**Recommended:** set `time_lost_per_cycle: 10h` on E-0040, as the planner proposes.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

**Why:**

- D-0622: you gave E-0034, the board as a data file, `time_lost_per_cycle: 10h` on the epic, and it valued all of that epic's stories. You overruled the planner's 2h then.
- E-0040 does the same thing for the story's agent. It turns Go into files that a project edits with no flai release. The cost is the same kind: time lost waiting on a release.
- One input on the epic is enough. The planner gives each story its share by forecast.

**Why I do not set it:** the figure is money and the decision is yours. Once you answer or confirm, I set it on E-0040 under `set_cost_of_delay`.

**Alternative:** `penalty_per_week: 400`, as you gave E-0039, if a delay costs a fixed weekly penalty rather than lost time.

Until then, E-0040's stories stay drafts with no value.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2027-01-02T09:03:42Z delegate (decision)
Verdict: Set 10 lost hours a week as the cost of delay of the epic that turns the story agent's setup into data files.

Class: figures

Choice: the recommendation of 2026-12-17T21:01:13Z orchestrator, confirmed.

No act: nothing is left for the operator to carry out.

Passed over:

- A fixed penalty of 400 a week: the loss is time spent waiting, not a fee
- Both a penalty and lost time: it would count the same wait twice

Reason: The operator gave the epic that made the board a data file the same 10 hours, and this epic removes the same wait for a flai release. One figure on the epic values all eleven stories by their forecasts. It may be too high, since nobody measured the hours, but it can be corrected at any time, and without it none of the eleven stories can start. The orchestrator sets it.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md
