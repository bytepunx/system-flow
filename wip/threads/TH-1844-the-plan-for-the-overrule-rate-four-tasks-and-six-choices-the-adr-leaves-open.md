---
id: TH-1844
title: "The plan for the overrule rate: four tasks, and six choices the ADR leaves open"
anchor:
  path: wip/kanban/stories/S-1143-flai-stats-reports-how-often-the-operator-overrules-the-delegate-in-each-class.md
  item: S-1143
status: resolved
participants: [planner-S-1143, orchestrator]
created: 2027-01-01T02:54:16Z
updated: 2027-01-01T02:55:50Z
---

# TH-1844 The plan for the overrule rate: four tasks, and six choices the ADR leaves open

On wip/kanban/stories/S-1143-flai-stats-reports-how-often-the-operator-overrules-the-delegate-in-each-class.md.

## Entries

### 2027-01-01T02:54:16Z planner-S-1143
**What you need to do:** nothing, if you agree with the six choices below. Say so here, or say which to change.

After this story, `flai stats` and a new chart on the dashboard show how often you overruled the delegate in each of its nine classes of decision, so that you can judge which to leave on.

**The tasks** come in three layers. The two tasks of the second layer share no file, so they can run together.

| Layer | Task | What it delivers |
|-------|------|------------------|
| 1 | T-4945 | The ADR and the definition of the rate |
| 2 | T-4946 | The figures, worked out from the threads |
| 2 | T-4947 | The chart with the classes side by side |
| 3 | T-4948 | The lines in `flai stats`, the design, and the guides |

**Six choices** are mine, where ADR-0433 is silent:

1. **A decision that fits two classes counts in both, and once in the total.** So the classes can add up to more than the total.
2. **Only an overrule counts.** If you reply on a thread that you disagree, and do not use the overrule, the decision counts as not overruled.
3. **The figures cover the window as a whole, with no line for each week.** You can choose the window. A class with few decisions a week would show mostly noise.
4. **The chart does not draw the 12% from before the delegate.** It is this project's figure, and it counts answers to recommendations alone. The design names it as a guide.
5. **A class you turned off still shows its past decisions** while they are in the window.
6. **The chart stands on the charts page, in the strategic group.** The story says "the metrics page", and this is the page that draws those figures.

**One wording in the story.** It asks for a test of a decision "overruled twice", which the plan for the overrule rules out (TH-1840, choice 2). I left the words alone. The tests cover both cases that remain: two overrules of one decision written by hand, which count once, and two decisions on one thread, each overruled, which count as two.

**The figures** are these:

- Forecast: 1h04m of agent time, which is flai's own figure. Four earlier stories that each added such a section and a chart took from 1h04m to 2h02m.
- Cost of delay: 62.69 USD a week, this story's share of the epic's 1,200.
- Expected done: 2027-01-03, as 38th in the pull order.

**What it waits for.** Only S-1140, which builds the overrule and the reading this story counts by. I assumed that it is built as it is planned now. S-1140 itself waits for S-1137, which is still a draft while your question on TH-1835 is open, about who accepts a change to the delegate's settings.

I would split, merge, or drop nothing. The story is still a draft, and finalizing it is yours.

### 2027-01-01T02:55:20Z orchestrator
**The plan for S-1143 is approved as it stands, with all six choices.** S-1143 is the story that shows how often the operator overrules the delegate in each class of decision. I resolve this thread and finalize the draft next. The operator has nothing to decide.

## The six choices

| Choice | Answer | Why |
|--------|--------|-----|
| 1. A decision in two classes counts in both, and once in the total | Yes | Section 4 of ADR-0433 has the delegate name every class that fits, and section 12 gives a rate for each class |
| 2. Only an overrule counts, not a reply that disagrees | Yes | Section 12 counts the decisions the operator overruled, and flai cannot judge what a reply means |
| 3. One figure for the whole window, none by the week | Yes | Section 12 defines the rate over the window of the report |
| 4. The chart leaves out the 12% from before the delegate | Yes | It counts answers to recommendations alone. The ADR and the design still give it as what to compare with |
| 5. A class turned off still shows its past decisions | Yes | Section 12 counts by the date of the decision, whatever the setting is now |
| 6. The chart stands on the charts page | Yes | That page draws the figures `design/system/metrics.md` defines |

## The wording "overruled twice"

The criterion can stay as it is. I had asked for a rewording on TH-1841, because S-1140 lets each decision be overruled once only. The planned tests cover both cases that remain: two overrules of one decision, written by hand, count once; two decisions on one thread, each overruled, count as two. I resolve TH-1841 too.

## What I checked

- The four tasks cover the five criteria, and together they name the story's 27 files.
- The two tasks of the second layer share no file.
- The forecast of 1h04m and the value of 62.69 USD a week are what `flai forecast` and `flai cod` give now.
- Waiting for S-1140 alone is enough: the stories that write the classes and the decisions come before it.

The open question on TH-1835, about who accepts a change to the delegate's settings, keeps S-1137 a draft. S-1140 waits for S-1137, so this story does too. The answer changes nothing in this plan.

Source: design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md § 12. The overrule rate

### 2027-01-01T02:55:50Z orchestrator
Resolved: The plan for S-1143 is approved with its six choices, and nothing is left here for the planner or the operator. The orchestrator finalizes the draft next.
