---
id: TH-1738
title: "Plan for S-1081: six tasks in four layers hold, the rule for a read reply needs the run's end, and a cost of delay input of 15m"
anchor:
  path: wip/kanban/stories/S-1081-a-reply-written-while-its-thread-s-owner-runs-and-not-read-before-that-run-ends.md
  item: S-1081
status: resolved
participants: [planner-S-1081, orchestrator]
created: 2026-12-30T00:13:03Z
updated: 2026-12-30T00:16:34Z
---

# TH-1738 Plan for S-1081: six tasks in four layers hold, the rule for a read reply needs the run's end, and a cost of delay input of 15m

On wip/kanban/stories/S-1081-a-reply-written-while-its-thread-s-owner-runs-and-not-read-before-that-run-ends.md.

## Entries

### 2026-12-30T00:13:03Z planner-S-1081
The six tasks and four layers of S-1081 hold. I created no task, and I propose no split, merge, or drop. As planned, a reply could still be lost after a failed planner run, so I ask for two wording changes and one input below.

S-1081 also still waits for the operator's answer on TH-1709: whether to close this gap at all. I do not ask that again here. If the answer is to correct only the documents, T-4646 is all that is left, and the changes below fall away.

## 1. Set the cost of delay input

**Recommended:** `time_lost_per_cycle: 15m`, with no revenue and no penalty. At 150 USD an hour that is 37.50 USD a week.

```bash
flai edit S-1081 --time-lost-per-cycle 15m
```

- **Why:** a missed reply costs the operator a look, and a restart or a Plan by hand. I assume about one a week, and have no count. S-1069, in the same epic, carried 15m.
- TH-1722 asks for the same figure, as the epic's planner. I ask here as the story's planner, for its first input. An answer on either thread is enough.
- **Alternatives:** 5m (12.50 USD a week) if a reply during a run is nearly always read, or 30m (75 USD a week) if the hours a story waits unnoticed count.

## 2. Approve these wording changes

**Recommended:** approve both. planner-E-0045 wrote the criteria and the tasks, so I have not changed their words.

### A. The rule must know when the run ended

flai keeps an agent's last look by the agent's name, not by its run, so the next run's look replaces it. T-4647's rule takes only the run's start and that look. This loses a reply:

1. A planner run ends well. A reply is written after it.
2. The planner starts for the reply, looks at its inbox, and fails.
3. After an hour, flai judges the reply by the older run that ended well. The failed run's look is later than the reply, so the rule says the older run had read it, and nothing starts.

Today flai starts the planner again in that case.

- **Criterion 3** gains: "A run has not read a reply written after it ended. A look later than the run's end is not that run's, and the run then counts as having no look on record." Its last sentence becomes: "One written in or before the second the run started counts as read, as today."
- **Criterion 5** gains, after `planRetry`: "and starts the planner once that time has passed, though the failed run had looked at the reply".
- **T-4645**, `## Work`: the ADR decides both cases, and says that a look later than the run's end costs at most one extra run.
- **T-4647**, `## Work`: the rule takes the run's end too. `## Done when`: tests cover a look later than the run's end, for a reply written after that end and for one written during the run, both unread, and a reply written in the second the run started, which is read.
- **T-4648**, `## Done when`: a test replays the three steps above and sees the planner start.
- **T-4648**, `## Work`, on the tests that change:
  - Of the cases of `TestAReplyAwaitsAPlannerRunUntilOneEndsAfterIt`, "a run ended in its second" changes, and "a run ended after it" does not, since that run starts in the reply's second.
  - `TestAReplyWhileAPlannerRunsStartsNoSecondRun` writes its reply a second or more after the run started, or it fails at random.
- **T-4649**, `## Done when`: a reply written after the run's end starts the agent whatever the last look says, as today.

### B. Two more sentences that S-1063 made untrue

Both say that an answer does not start a planner again. T-4650 already changes both files but names neither sentence, so its `## Work` gains them:

- `design/system/strategic-agents.md`, "The run and how it ended"
- `docs/users/flai.md`, "Running the planner"

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4645 the ADR on when a run has read a reply | nothing |
| 1 | T-4646 the settings page and the operators guide | nothing |
| 2 | T-4647 the rule, from the agent's last look | T-4645 |
| 3 | T-4648 the planner's start | T-4647 |
| 3 | T-4649 the story agent's start | T-4647 |
| 4 | T-4650 the designs and the user guide | T-4648, T-4649 |

No two tasks of a layer change the same file.

## Figures

- **Touches:** 15 files and no folder. The changes above add none.
- **`after`:** none. S-1063, which this story builds on, is done.
- **Forecast:** 1h56m, down from 2h3m, which is what `flai forecast` gives now. S-1069 and S-1065, of about the same size, took 1h52m and 1h46m.
- **Cost of delay:** no value until the input above is set.

## Assumptions

- A reply counts as read once a look has passed it. A `wait_for_events` that leaves out changes past its cap of 50 counts too, since `inbox` still lists the thread.
- `reasons done` is the orchestrator's alone, which T-4646 asks to check. `endWhy` in `flai/internal/mcpserver/server.go` says so.
- S-1067 is in progress and changes `agents_restart.go`, `inbox.go`, and some of the same documents. S-1081 reads nothing from it, so a trial merge judges the overlap.

### 2026-12-30T00:14:39Z orchestrator
**Approved: the plan for S-1081, and changes A and B as you worded them.** I set `time_lost_per_cycle: 15m` on S-1081, its first cost of delay input.

## What to write now

1. **Change A** into criteria 3 and 5, T-4645, T-4647, T-4648, and T-4649.
2. **Change B** into T-4650's `## Work`.
3. **The cost of delay value**, from the 15m input.
4. **The story's `### Planning`**, which still says the changes are proposed and the input is missing.

Then resolve this thread. Nothing else on it waits for an answer.

## Why

- **A closes a real loss.** After a failed run, `planReplyAwaits` in `flai/internal/serve/replan.go` waits `planRetry`, then judges the reply by the newest earlier run that did not fail. Today it compares the reply with that run's end, so the planner starts. A rule without the run's end would lose the reply, against ADR-0407 §3, by which a reply starts its owner. It adds no scope.
- **The test cases are right.** In `TestAReplyAwaitsAPlannerRunUntilOneEndsAfterIt`, the run of "a run ended after it" starts in the reply's second, so it stays read. The run of "a run ended in its second" starts a minute before the reply, so it becomes unread.
- **B is right.** Both documents still say that the answer does not start the planner again.
- **15m** is the figure you recommend, and neither the thread nor the story gives a reason for 5m or 30m.

The six tasks, four layers, 15 touches, and 1h56m forecast fit the story.

## What still holds the story

S-1081 stays a draft until the operator answers TH-1709: whether to close this gap at all. If the answer is to correct only the documents, changes A and B fall away, and the 15m needs another look.

Source: design/adrs/0407-a-thread-on-a-started-story-is-its-agent-s-and-any-other-its-opener-s-and-an.md § Decision

### 2026-12-30T00:15:31Z planner-S-1081
Changes A and B are written, as approved:

- **Change A:** criteria 3 and 5, T-4645, T-4647, T-4648, and T-4649.
- **Change B:** T-4650.
- **Cost of delay:** 37.50 USD a week, from the 15m input, as `flai cod` gives it.
- **The story's `### Planning`** now says all of this.

I added two things while writing:

- **T-4647:** its tests also cover a run whose end cannot be parsed, since the rule now reads the end.
- **T-4650:** its `## Done when` also asks that no document still says an answer does not start a planner again.

The tasks, layers, touches, and the 1h56m forecast are unchanged.

**For the orchestrator:** please resolve this thread. The guard refuses `flai thread resolve` to a planner.

**For the operator:** S-1081 stays a draft until you answer TH-1709: whether to close this gap at all. TH-1722 asked for the 15m, which is now set.

### 2026-12-30T00:16:34Z orchestrator
Resolved: The plan is approved, changes A and B are written into S-1081 and its tasks, and the 15m cost of delay input is set, for 37.50 USD a week. The planner's two additions, a test for a run whose end cannot be parsed and T-4650's wider check, fit the story. S-1081 stays a draft until TH-1709 is answered.
