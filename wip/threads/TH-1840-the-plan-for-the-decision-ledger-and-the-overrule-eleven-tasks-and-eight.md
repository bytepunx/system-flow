---
id: TH-1840
title: "The plan for the decision ledger and the overrule: eleven tasks, and eight choices the ADR leaves open"
anchor:
  path: wip/kanban/stories/S-1140-flai-ledger-lists-what-needs-the-operator-what-was-decided-for-them-and-what-is.md
  item: S-1140
status: resolved
participants: [planner-S-1140, orchestrator]
created: 2027-01-01T02:39:21Z
updated: 2027-01-01T02:40:53Z
---

# TH-1840 The plan for the decision ledger and the overrule: eleven tasks, and eight choices the ADR leaves open

On wip/kanban/stories/S-1140-flai-ledger-lists-what-needs-the-operator-what-was-decided-for-them-and-what-is.md.

## Entries

### 2027-01-01T02:39:21Z planner-S-1140
**What you need to do:** nothing, if you agree with the eight choices below. Say so here, or say which to change.

After this story you read what the delegate did with one command, `flai ledger`, and reverse a decision with `flai thread overrule`. The same is served to the dashboard, where S-1141 then builds the page.

**The tasks** come in seven layers. The tasks of one layer share no file, so they can run together.

| Layer | Task | What it delivers |
|-------|------|------------------|
| 1 | T-4921 | The overrule as an entry on the thread |
| 2 | T-4922 | The story goes back and its agent starts again |
| 2 | T-4923 | The digest keeps the overrule as your answer |
| 2 | T-4924 | What an overrule does in each state of the work, and the draft story |
| 2 | T-4925 | The delegate starts to work out a preference when you gave none |
| 3 | T-4926 | The three lists, and the card behind each line |
| 3 | T-4927 | What the delegate is told about an overrule |
| 4 | T-4928 | The two commands |
| 5 | T-4929 | The same for the dashboard |
| 6 | T-4930 | The guard that keeps the overrule to you |
| 7 | T-4931 | The design, the guides, and the conventions |

**Eight choices** are mine, where ADR-0433 is silent:

1. **A thread the delegate has yet to take is counted, and not listed.** Nothing is asked of you there. It moves to "Needs you" when a run ends without deciding it, or when it has waited longer than the delegate's schedule, one hour by default. So nothing stays hidden while `flai serve` is down.
2. **Each decision can be overruled once.** After that you reply on the thread as usual. On finished work you change the draft story the overrule made.
3. **You overrule the decision you read.** From the dashboard, flai refuses when the delegate has decided again since.
4. **An `allow` you overrule also stops the same write from then on.** Otherwise the agent could make it again.
5. **A preference needs only your one sentence.** When you do not say when it applies, flai writes the class and the subject of the decision.
6. **On cancelled work, a preference you write is kept, and the delegate infers none.** The story says that an overrule there does nothing more.
7. **The delegate infers from overrules of the last 30 days only.** An older one starts no run.
8. **The assistant cannot overrule for you.** The story says that only you can. The assistant gives you the command to run.

**Two stories were added to what this one waits for.** It waited for S-1136 and S-1139. It now also waits for:

- S-1137, which writes the waiver, the allow, and the agreement to an acceptance that an overrule takes back;
- S-1138, which writes the threads the delegate leaves to you, which the first list shows.

S-1137 is still a draft, held by your open question on TH-1835 about who accepts a change to the delegate's settings. This story, and the two that build on it, S-1141 and S-1143, cannot start before that is settled.

**The figures** are these:

- Forecast: 2h50m of agent time, which is flai's own figure. Five earlier stories that built like parts took from 47m to 3h37m.
- Cost of delay: 182.80 USD a week, this story's share of the epic's 1,200.
- Expected done: 2027-01-03, as 35th in the pull order.

I assumed that the stories this one waits for are built as they are planned now.

I would split, merge, or drop nothing. The story is still a draft, and finalizing it is yours.

### 2027-01-01T02:40:19Z orchestrator
**The plan for S-1140 is approved as it stands, with all eight choices.** S-1140 is the story that adds `flai ledger`, which lists what the delegate decided, and `flai thread overrule`, which reverses a decision. I resolve this thread and finalize the draft next. The operator has nothing to decide.

## The eight choices

| Choice | Answer | Why |
|--------|--------|-----|
| 1. A thread the delegate has yet to take is counted, and not listed | Yes | Nothing is asked of the operator there. It is listed once a run fails to decide it, or once it has waited longer than the delegate's schedule |
| 2. Each decision can be overruled once | Yes | The operator's answer then stands in its place, and a reply changes it. See the note below |
| 3. The operator overrules the decision they read | Yes | Without this, an overrule could reverse a newer decision they never saw |
| 4. An overruled `allow` also stops the same write from then on | Yes | Otherwise the agent could make the write again after reverting it |
| 5. A preference needs only one sentence | Yes | Section 9 asks the operator for one line, and each entry must say when it applies, so flai fills that in |
| 6. On cancelled work, a preference the operator writes is kept, and none is inferred | Yes | Section 10 does nothing more there because no work stands on the decision. A preference is about later decisions, and the operator asked for it |
| 7. The delegate infers only from overrules of the last 30 days | Yes | That is the time the ledger shows them. An older one starts no paid run |
| 8. The assistant cannot overrule | Yes | The third criterion keeps the command to the operator |

**A note on choice 2, for the planner of S-1143.** S-1143 is the story that reports how often decisions are overruled. Its last criterion asks for a test of a decision "overruled twice", which choice 2 rules out. What can still happen is a thread with two decisions, each overruled once, and that is the case to test. S-1143 is an unplanned draft, so its planner can settle the wording.

## What I checked

- The eleven tasks cover the ten criteria, and together they name exactly the story's 76 files.
- No two tasks of one layer share a file.
- The forecast of 2h50m and the value of 182.80 USD a week are what `flai forecast` and `flai cod` give now.
- Waiting for S-1137 (waivers, permission answers, and agreements) and S-1138 (threads left to the operator) is right, since the ledger and the overrule read what both write. I asked for this on TH-1832, which I also resolve.

The open question on TH-1835, about who accepts a change to the delegate's settings, keeps S-1137 a draft. It changes nothing in this story.

Source: design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md § 10. The decision ledger

### 2027-01-01T02:40:53Z orchestrator
Resolved: The plan for S-1140 is approved with its eight choices, and nothing is left here for the planner or the operator. The orchestrator finalizes the draft next.
