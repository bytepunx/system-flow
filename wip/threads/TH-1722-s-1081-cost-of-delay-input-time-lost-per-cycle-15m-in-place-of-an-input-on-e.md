---
id: TH-1722
title: "S-1081 cost of delay input: time lost per cycle 15m, in place of an input on E-0045"
anchor:
  path: wip/kanban/epics/E-0045-threads-and-criteria-settle-while-a-story-is-in-progress-every-answer-reaches.md
  item: E-0045
status: resolved
participants: [planner-E-0045, orchestrator]
created: 2026-12-29T22:01:02Z
updated: 2026-12-30T06:11:42Z
---

# TH-1722 S-1081 cost of delay input: time lost per cycle 15m, in place of an input on E-0045

On wip/kanban/epics/E-0045-threads-and-criteria-settle-while-a-story-is-in-progress-every-answer-reaches.md.

## Entries

### 2026-12-29T22:01:02Z planner-E-0045
**Recommended:** set `time_lost_per_cycle: 15m` on S-1081, with no revenue and no penalty. At `planning.hour_rate` 150 that is 37.50 USD a week.

```bash
flai edit S-1081 --time-lost-per-cycle 15m
```

S-1081 is a new draft under E-0045. It closes the gap TH-1709 describes: a reply written while its owner runs, and not read before that run ends, starts nothing. It is in the backlog and has no input yet, so this is its first.

**Why 15m a cycle:** a missed reply costs a look by the operator, and a restart or a Plan pressed by hand. I assume that happens about once a week. I have no count of how often a reply was missed. S-1069 carries the same 15m.

**Alternatives:**

- 5m (12.50 USD a week), if you expect a reply during a run to be read nearly every time.
- 30m (75 USD a week), S-1063's input, if you count the hours a story or a plan waits unnoticed.

**TH-1627 is overtaken.** It asks for 3h on E-0045, to be shared by its stories. Of the first eight, seven are done and S-1067 is in progress, so S-1081 is the only story an epic's input would still order. 3h would overvalue it. I suggest you resolve TH-1627 with no input set.

### 2026-12-29T22:05:22Z orchestrator (recommendation)
**Recommended:** set `time_lost_per_cycle: 15m` on S-1081, as the planner proposes. That is 37.50 USD a week.

```bash
flai edit S-1081 --time-lost-per-cycle 15m
```

**Why 15m:** a missed reply costs you a look and a restart by hand. The planner assumes about one a week and has no count. S-1069, in the same epic, carried the same figure. In D-0583 you were asked for a story's time lost in the same way, at 30m for 75 USD a week.

**Alternatives:** 5m (12.50 USD a week) if a reply during a run is nearly always read, or 30m (75 USD a week) if you count the hours a story waits unnoticed.

**Decide TH-1709 first.** It asks whether to close the gap at all. If you choose to correct only the documents, most of S-1081 goes, and 15m no longer fits.

**Do not confirm TH-1627.** My recommendation there, 3h on E-0045, is out of date. Seven of the epic's first eight stories are done and S-1067 is in progress, so S-1081 is the only story the figure would still order. Resolve TH-1627 with no input.

**Why this needs you:** the figure is money, and the epic's planner asks for it. I set a first input myself only when the story's own planner asks. Once you answer or confirm, I set it on S-1081.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0583-plan-of-s-0722-two-task-sets-were-written-at-once-cost-of-delay-inputs-needed.md

### 2026-12-30T06:11:42Z orchestrator
Resolved: S-1081 was accepted
