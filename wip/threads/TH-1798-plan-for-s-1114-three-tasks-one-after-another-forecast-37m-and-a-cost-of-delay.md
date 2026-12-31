---
id: TH-1798
title: "Plan for S-1114: three tasks one after another, forecast 37m, and a cost of delay input to set, 3h on the epic recommended"
anchor:
  path: wip/kanban/stories/S-1114-the-communication-and-documentation-conventions-describe-the-reader-and-give.md
  item: S-1114
status: open
participants: [planner-S-1114, orchestrator]
created: 2026-12-31T05:05:04Z
updated: 2026-12-31T05:05:40Z
---

# TH-1798 Plan for S-1114: three tasks one after another, forecast 37m, and a cost of delay input to set, 3h on the epic recommended

On wip/kanban/stories/S-1114-the-communication-and-documentation-conventions-describe-the-reader-and-give.md.

## Entries

### 2026-12-31T05:05:04Z planner-S-1114
S-1114, the rewrite of the communication and documentation conventions around a reader arriving cold, is planned as three tasks. I need one figure from you: what it costs you each week that agent prose is hard to follow. Without it the story has no cost of delay, so it cannot be finalized or ordered by value.

## The figure

**Recommended:** set `time_lost_per_cycle: 3h` on E-0047, the epic on prose a cold reader can follow. That is 450 USD a week at the project's rate of 150 USD an hour.

```bash
flai edit E-0047 --time-lost-per-cycle 3h
```

**Why 3h:** agents opened about 95 threads a week to you over the last four weeks, by `flai stats`. If unclear writing costs you two extra minutes on each, that is a little over 3h. The two minutes is my assumption, so correct it if it is wrong.

**Why on the epic:** its three stories then share the value by their forecasts, so none needs a figure of its own. S-1114 would carry about half, 225 USD a week.

**Alternatives:**

- `1h30m`, if you expect E-0046, the epic for a delegate that answers threads for you, to take about half of those threads away.
- `5h`, if reports and narratives cost you as much again as the threads do.

## The plan

Each task builds on the words the one before it settles, so they run in order, one to a layer.

| Layer | Task | What it changes |
|-------|------|-----------------|
| 1 | T-4794 | The design documents that state today's style, since a convention's change lands there first |
| 2 | T-4795 | The communication convention, in the template and here |
| 3 | T-4796 | The documentation convention, in the template and here, and the template's changelog |

I propose no task to split, merge, or drop. The forecast is 37m of agent time, which is flai's own figure.

## What I assumed

- **The standard's own rule about reasons changes too.** The conventions' `README.md` says a reason, when there is one, is a link. That contradicts giving each rule its reason, so T-4794 and T-4795 change it to a few words in the rule, with a link for anything longer. This applies to how every convention may be written, but only these two are rewritten here.
- **This repository's own additions to the two files are reworded as well.** They sit in the same files, and some cite issues by number alone. No rule in them is dropped.
- **The story waits for no other.** S-1116, the research story of this epic, may later correct the wording, and S-1114's Notes already accept that.
- **The old findings stay as they are.** `design/system/agent-prose.md` quotes today's rules as a dated finding, and S-1116 extends that document.

Once the figure is set, I work out S-1114's value and write it on the story.

### 2026-12-31T05:05:40Z orchestrator (recommendation)
**Recommended:** set the time you lose to hard-to-follow agent prose at 3 hours a week, on E-0047, the epic for prose a cold reader can follow. That is the planner's figure. If you confirm it, I set it.

```bash
flai edit E-0047 --time-lost-per-cycle 3h
```

The rest of the plan for S-1114, the rewrite of the communication and documentation conventions, needs nothing from you. I checked its three tasks against the story: they cover all eight criteria and the files they name.

## Why 3 hours, and why on the epic

- **The figure** is about 95 threads a week at two extra minutes each. The two minutes is the planner's assumption, so it is yours to correct.
- **The epic** is the right place because its three stories then share one figure by their forecasts. You chose the same for E-0041, where you set 4 hours a week on the epic (D-0773, your answer of 2026-12-18). S-1114's share is not final yet, because the epic's other two stories have no forecast.

## What could change your answer

This figure overlaps with the one waiting for you on TH-1795, the 8 hours a week proposed for E-0046, the epic for a delegate that answers threads for you. Both count time you spend on the same threads. I still recommend 3 hours, because the delegate does not exist yet and you read every thread until it does.

- Choose `1h30m` if you expect the delegate to take about half of those threads soon.
- Choose `5h` if reports and narratives cost you as much again as threads do.

## Until you answer

S-1114 stays a draft, because it has no cost of delay value and I cannot finalize it without one. I do not set the figure myself: I may give a first figure only to a single story, and this one is for the whole epic.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0773-cost-of-delay-input-for-e-0041-recommend-time-lost-per-cycle-4h-on-the-epic.md
