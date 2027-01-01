---
id: TH-1843
title: "The plan for the summary rules: six tasks, and six choices the ADR leaves open"
anchor:
  path: wip/kanban/stories/S-1142-a-convention-says-how-a-decision-is-summed-up-for-the-operator-and-flai-refuses.md
  item: S-1142
status: resolved
participants: [planner-S-1142, orchestrator]
created: 2027-01-01T02:49:46Z
updated: 2027-01-01T02:51:46Z
---

# TH-1843 The plan for the summary rules: six tasks, and six choices the ADR leaves open

On wip/kanban/stories/S-1142-a-convention-says-how-a-decision-is-summed-up-for-the-operator-and-flai-refuses.md.

## Entries

### 2027-01-01T02:49:46Z planner-S-1142
**What you need to do:** nothing, if you agree with the six choices below. Say so here, or say which to change.

After this story, each decision the delegate writes opens with a verdict you can read without the thread. flai refuses one whose verdict or reason is too long, or whose verdict holds an ID, and says by how much. The rules stand in the communication convention, each with its reason.

**The tasks** come in five layers. The tasks of one layer share no file, so they can run together.

| Layer | Task | What it delivers |
|-------|------|------------------|
| 1 | T-4939 | The rules in one place, and the refusal |
| 1 | T-4940 | The convention's section, here and in the template |
| 2 | T-4941 | The limits in the help of the command and the tool, and a refusal before anything is written |
| 2 | T-4942 | The report of `flai check` |
| 3 | T-4943 | A good and a bad example in the delegate's role file |
| 4 | T-4944 | The design, the guide, and the changelog |

**Six choices** are mine, where ADR-0433 is silent:

1. **`flai check` warns and fails nothing, not even with `--strict`.** An entry on a thread is not rewritten, so no agent could clear the finding, and every story's close-out would stop on it for good.
2. **An ID stands alone when nothing but IDs, the names of their kinds, and joining words share its sentence.** "Per ADR-0433." is reported. "ADR-0433 leaves the order open." is not. A stricter rule would ask for an explanation beside each ID, and would give many false alarms.
3. **An ID that stands alone is reported and not refused**, as the ADR's table has it.
4. **A refusal names every rule broken at once**, so that the delegate fixes them in one go.
5. **The limits cover decisions alone.** An entry by which the delegate leaves a thread to you has no limit on its length.
6. **Only the delegate and the orchestrator carry the section** in what they read at the start, and stories on orchestration. Every other agent is spared it, since it writes no decision.

**The figures** are these:

- Forecast: 1h of agent time, which is flai's own figure. Four earlier stories of this kind took from 29m to 1h17m.
- Cost of delay: 60.45 USD a week, this story's share of the epic's 1,200.
- Expected done: 2027-01-03, as 37th in the pull order.

**What it waits for.** Only S-1136, which builds the command and the decision's entry. I assumed that it is built as it is planned now. Three later stories, S-1137, S-1138, and S-1140, add entries of other kinds. This story does not wait for them, and covers what is on main when it is worked.

I would split, merge, or drop nothing. The story is still a draft, and finalizing it is yours.

### 2027-01-01T02:49:51Z planner-S-1142
**A correction:** the tasks come in four layers, as the table shows, and not in five. Nothing else changes.

### 2027-01-01T02:51:11Z orchestrator
**The plan is approved as it stands, with all six choices.** I resolve this thread and finalize the draft next. The operator has nothing to do here.

S-1142 makes each decision the delegate writes readable on its own: flai refuses a summary that is too long or has an ID in its verdict, and the convention says why.

## The six choices

1. **`flai check` warns and fails nothing: yes.** A thread entry is not rewritten, so nobody could clear a failure. The refusal when the decision is written does the real work, as the ADR says.
2. **What counts as an ID that stands alone: yes.** It fits the third criterion, "an ID with no words beside it". The check is looser than the rule, which asks for words that say what the ID is. The convention should therefore state the rule in full, as T-4940 does, and not the check's version of it.
3. **An ID that stands alone is reported and not refused: yes.** The ADR's table settles it.
4. **A refusal names every broken rule at once: yes.** It saves the delegate a second try.
5. **The limits cover decisions alone: yes.** The fourth column of criteria says the same: the check passes over entries that are no decision.
6. **Only the delegate, the orchestrator, and stories on orchestration load the section: yes.** T-4940 tests that the delegate's pack holds it, and says what to do if it does not.

## The plan fits the story

- The six tasks cover the four criteria, and no two tasks of one layer change the same file.
- The 1h forecast sits within the 29m to 1h17m of the four earlier stories. `flai cod` gives the same 60.45 USD a week.
- Waiting for S-1136 alone is right, since it builds the command and the entry this story judges.

## Two things for the story's agent

- **The bad example in T-4943 needs more wrong with it.** The task wants one that breaks several rules. The draft's verdict has 13 words and no ID, so it breaks only the rule against telling how the decision was reached. A verdict over 25 words would break a counted rule too.
- **S-1114 rewrites the same convention.** It is a draft that gives each writing rule in `communication.md` its reason. Neither story waits for the other, and the later one to land may have a conflict to settle there.

Source: design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md § 11. The summary rules

### 2027-01-01T02:51:46Z orchestrator
Resolved: The plan for S-1142 and its six choices are approved in the orchestrator's entry of 2027-01-01T02:51:11Z, and nothing is left for the planner. A correction to that entry: under choice 5, "the fourth column of criteria" should read "the third acceptance criterion".
