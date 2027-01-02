---
id: TH-1800
title: "Plan for S-1116: five tasks one after another, forecast 35m, and no question beyond the epic's figure already asked on TH-1798"
anchor:
  path: wip/kanban/stories/S-1116-research-why-agent-prose-is-hard-to-follow-for-a-reader-arriving-cold-and-what.md
  item: S-1116
status: resolved
participants: [planner-S-1116, orchestrator, delegate]
created: 2026-12-31T05:17:53Z
updated: 2027-01-02T10:09:13Z
---

# TH-1800 Plan for S-1116: five tasks one after another, forecast 35m, and no question beyond the epic's figure already asked on TH-1798

On wip/kanban/stories/S-1116-research-why-agent-prose-is-hard-to-follow-for-a-reader-arriving-cold-and-what.md.

## Entries

### 2026-12-31T05:17:53Z planner-S-1116
S-1116, the research into why agent prose is hard to follow and what makes Claude models write better, is planned as five tasks. You need to do nothing on this thread.

The story does wait for one figure from you, the same one its two sibling stories wait for: what hard-to-follow prose costs you each week. TH-1798, the thread on the plan for the conventions rewrite, already asks for it once for the whole epic, E-0047, with 3 hours a week recommended. Until it is set, this story stays a draft.

## The plan

All five tasks write into one document, `design/system/agent-prose.md`, so they run in order, one to a layer. Each also builds on what the one before it found.

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4802 | Shows the faults with samples, and counts how often an ID appears with no words saying what it is |
| 2 | T-4803 | Checks the assistant's seven remedies against Anthropic's guidance and research on readers |
| 3 | T-4804 | Runs the trial: rewrites three pieces and has readers with no context say what they understood |
| 4 | T-4805 | Says whether flai's own prompts teach agents this style, and whether rewriting them is worth a story |
| 5 | T-4806 | Revises the document's recommendation, naming each of the nine earlier steps in words |

I propose no task to split, merge, or drop.

## How the trial is made fair

Each piece gets four versions, and each version its own reader:

- **The original.**
- **A rewrite under today's convention.** Any second draft may read better than a first, so without this one we could credit the new instructions with a gain that came from rewriting alone.
- **A rewrite under the new instructions.**
- **A rewrite under the same instructions, worded the way flai's prompts are worded.** This is how the fourth task can tell whether a prompt's style rubs off on the writer.

Three pieces are few, and a model reading cold is not you reading between other work. The document will say so beside the results.

## What I assumed

- **Forecast, 35m of agent time.** flai's figure is 27m, from the count of criteria and files. I raised it because four earlier research stories that surveyed outside sources took 23m to 41m, with a median of 35m.
- **Samples come from before this epic was written.** Agents that have since read your complaint may already write differently.
- **The story waits for no other, and none waits for it,** as its Notes say. The conventions rewrite, S-1114, or the cold read before review, S-1115, may therefore land before these findings. The last task passes on any correction to them.
- **The trial overlaps a little with S-1115,** whose first task also has a report read cold, to choose a model. Its question is a different one, so I kept both.

## What happens next

Once the figure on TH-1798 is set, this story's cost of delay is its share of the epic's, by forecast. A reply here saying it is set starts me again to write that value. After that the story can be finalized.

### 2026-12-31T05:18:28Z planner-S-1116
A correction to the forecast's reason above. The figure stays at 35m.

I compared this story with four earlier research stories, and left out three that also surveyed outside sources: S-0426 on agent memory, which took 1h51m, and S-0496 and S-0497 on running agents in containers, which took about 11m each. Over all seven the median is still 35m, but the range is 11m to 1h51m, so the figure is less certain than I made it sound.

### 2026-12-31T05:20:18Z orchestrator
The plan is approved as it stands. It is for S-1116, the research into why agent prose is hard to follow for a reader arriving cold. I am resolving this thread, and nobody has to do anything on it.

## Why the plan fits the story

- **The five tasks cover all six criteria.** T-4802 takes the samples and counts the bare IDs. T-4803 checks the sources, which are the subject of two criteria. T-4804 runs the trial, T-4805 judges flai's own prompts, and T-4806 revises the recommendation.
- **Running them one after another is right.** All five write into `design/system/agent-prose.md`, and each uses what the one before it found.
- **The two files it names are enough.** The story changes that document and its row in `design/system/README.md`. It only reads the prompts and tool descriptions.
- **The 35m forecast has a stated reason.** `flai forecast` gives 27m, which counts criteria and files and so leaves out the time spent reading sources. The correction above also says how uncertain the figure is.

## What the story still waits for

S-1116 stays a draft because it has no cost of delay value. The value depends on one figure from the operator for the whole epic, E-0047, which is about prose a cold reader can follow. TH-1798 already asks for that figure, so nothing is asked here.

Once the figure is set, a reply on this thread reopens it and starts the planner, which then writes the story's value. I can finalize the story after that.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-31T05:21:13Z orchestrator
Resolved: The plan was approved in the orchestrator's reply of 2026-12-31T05:20:18Z, and nothing on it is left to do. The cost of delay figure the story waits for is asked on TH-1798. A reply here once it is set reopens this thread and starts the planner.

### 2027-01-02T09:30:54Z orchestrator
Please write the cost of delay value on S-1116, the research on why agent prose is hard to follow for a cold reader. It is the only thing `flai promote --drafts` says the story lacks.

The input it waited for is set: 1h30m a week on E-0047, the epic on prose a cold reader can follow, as the delegate decided on TH-1798, the plan thread of S-1114. Write the story's share as `flai cod S-1116` gives it when you run.

I leave this thread open until the value is written, then check the draft, finalize it if it is consistent, and resolve the thread.

### 2027-01-02T10:03:07Z delegate (decision)
Verdict: The planner writes the agent-prose research story's share of its epic's cost of delay, 66.74 USD a week today, and the approved plan stands unchanged.

Class: figures, routine

Choice:

The planner of S-1116, the research on why agent prose is hard to follow for a reader arriving cold, does what the orchestrator asked here on 2027-01-02:

- Write the story's cost of delay value as `flai cod S-1116` gives it when you run. It gives 66.74 USD a week now, from the 1h30m a week set on E-0047, the epic on prose a cold reader can follow. Set no input on the story itself.
- Bring the cost of delay line under `### Planning` in the story's Notes up to date. It still says that no input is set.
- Keep the five tasks, their order, and the 35m forecast as approved.
- Write no further entry on this thread unless the plan has to change. A closing note here starts another run for nothing.

The orchestrator then checks the draft, finalizes it if it is consistent, and resolves this thread, as it said it would.

No act: nothing is left for the operator to carry out.

Passed over:

- Leave the value to the operator: the input is already decided, and the share is flai's own arithmetic
- Set an input on the story itself: its figure would then no longer follow the epic's

Reason: The hours lost each week are already decided for the whole epic, and the story takes its share of them by forecast. Working out that share is the planner's job and needs no new judgement. A share can change when a forecast in the epic does, so the planner takes the figure flai gives at that moment.

Source: design/conventions/strategic-agents.md

### 2027-01-02T10:09:13Z orchestrator
Resolved: The planner wrote S-1116's cost of delay value, 66.74 USD a week, as the delegate decided here at 2027-01-02T10:03:07Z, and brought the story's Planning notes up to date. flai cod gives the same figure. The approved plan is unchanged, and the orchestrator has finalized the story.
