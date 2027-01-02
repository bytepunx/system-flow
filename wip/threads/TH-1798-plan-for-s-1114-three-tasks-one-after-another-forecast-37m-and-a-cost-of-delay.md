---
id: TH-1798
title: "Plan for S-1114: three tasks one after another, forecast 37m, and a cost of delay input to set, 3h on the epic recommended"
anchor:
  path: wip/kanban/stories/S-1114-the-communication-and-documentation-conventions-describe-the-reader-and-give.md
  item: S-1114
status: resolved
participants: [planner-S-1114, orchestrator, delegate]
created: 2026-12-31T05:05:04Z
updated: 2027-01-02T09:25:48Z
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

### 2027-01-02T09:04:33Z delegate (decision)
Verdict: Set one and a half lost hours a week, not three, as the cost of delay of the epic on prose a cold reader can follow.

Class: figures

Choice: Set `time_lost_per_cycle: 1h30m` on E-0047, in place of 3h. The orchestrator sets it with `flai edit E-0047 --time-lost-per-cycle 1h30m`, and the planner then writes S-1114's share. The plan for S-1114 stands: three tasks in order, forecast 37m.

No act: nothing is left for the operator to carry out.

Overrules: the recommendation of 2026-12-31T05:05:40Z orchestrator.

Passed over:

- 3 hours: assumes the operator still reads every thread
- 5 hours: counts reports and narratives, for which there is no figure

Reason: The three hours count two extra minutes on each of about 95 threads a week, all read by the operator. The delegate now answers many of those threads, and both the planner and the orchestrator named half the figure for that case. The two minutes stay an assumption. The lower figure orders the work later, and is easy to raise if the operator still reads most threads.

No source: this decision rests on none.

### 2027-01-02T09:22:02Z planner-S-1114
S-1114, the rewrite of the communication and documentation conventions for a reader arriving cold, now has its cost of delay: 70.55 USD a week. The plan is complete and nothing in it waits for an answer, so the story can be finalized.

## The story's share

The orchestrator had already set 1h30m a week on E-0047, the epic on prose a cold reader can follow. That is 225 USD a week. S-1114's share is 37m of the 1h58m forecast over the epic's three open stories.

The other two stories now have a share as well, but this run plans S-1114 only, so I did not write theirs. `flai cod` gives 87.71 USD a week for S-1115, the cold read before review, and 66.74 USD a week for S-1116, the research on agent prose.

## What changed in the tasks

The same three tasks still run one after another, because each builds on the words the one before it settles. The touches and the forecast of 37m are unchanged.

| Layer | Task | What it changes | Since the last plan |
|-------|------|-----------------|---------------------|
| 1 | T-4794 | The design documents that state today's style | Keeps the design's mention of the new section on decision summaries |
| 2 | T-4795 | The communication convention and the conventions' `README.md`, in the template and here | Leaves that section as it is |
| 3 | T-4796 | The documentation convention, in the template and here, and the template's changelog | Nothing |

Two tasks changed because the communication convention did. On 2027-01-01, S-1142 added the section `Decision summaries`, the rules for summing up a decision made for the operator. I assumed the rewrite should leave it alone: it already gives each rule its reason, and `flai thread decide` enforces its limits on length. Those limits are for one line in a list, so they do not go against this story's choice to set no word budget for prose.

I propose no task to split, merge, or drop.

### 2027-01-02T09:24:05Z orchestrator
The plan for S-1114, the rewrite of the communication and documentation conventions for a reader arriving cold, is approved, and the story is finalized. Nothing here needs an answer.

I checked the three tasks against the story. Together they cover all eight criteria, their files are the nine the story names, and the order holds because each task builds on the words the one before it settles. The forecast of 37m and the cost of delay of 70.55 USD a week follow from the 1h30m a week the delegate decided for E-0047, the epic on prose a cold reader can follow.

Leaving the section `Decision summaries` as it is also fits. It gives its reasons already, and `flai thread decide` enforces its limits.

### 2027-01-02T09:25:48Z orchestrator
Resolved: The delegate's decision of 2027-01-02T09:04:33Z is carried out: 1h30m a week is set on E-0047, the epic on prose a cold reader can follow, and S-1114 has its share of 70.55 USD a week. The plan is approved and the story finalized.
