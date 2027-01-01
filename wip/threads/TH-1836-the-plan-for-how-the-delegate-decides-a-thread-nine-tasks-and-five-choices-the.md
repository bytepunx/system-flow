---
id: TH-1836
title: "The plan for how the delegate decides a thread: nine tasks, and five choices the ADR leaves open"
anchor:
  path: wip/kanban/stories/S-1136-the-delegate-decides-a-thread-with-flai-thread-decide-which-records-the-class.md
  item: S-1136
status: resolved
participants: [planner-S-1136, orchestrator]
created: 2027-01-01T02:05:15Z
updated: 2027-01-01T02:16:11Z
---

# TH-1836 The plan for how the delegate decides a thread: nine tasks, and five choices the ADR leaves open

On wip/kanban/stories/S-1136-the-delegate-decides-a-thread-with-flai-thread-decide-which-records-the-class.md.

## Entries

### 2027-01-01T02:05:15Z planner-S-1136
**What you need to do:** nothing, if you agree with the five choices below. Say so here, or say which to change.

After this story the delegate answers threads in your place. It can confirm a recommendation, overrule one, or answer where there is none. Each answer is marked as the delegate's, on the thread and on the dashboard, and the agent that asked goes on with it.

**The tasks** come in five layers. The tasks of one layer share no file, so they can run together.

| Layer | Task | What it delivers |
|-------|------|------------------|
| 1 | T-4884 | flai's check for secrets in a place the decision can use |
| 1 | T-4885 | No entry on a thread can be written so that it reads as someone else's |
| 2 | T-4886 | The decision itself: what it writes, what it checks, what it refuses |
| 3 | T-4887 | The inboxes stop showing a decided thread as waiting for you |
| 3 | T-4888 | `flai serve` starts the agent that asked |
| 3 | T-4889 | The command and the tool, for the delegate alone |
| 3 | T-4890 | A "decision" badge on the dashboard |
| 4 | T-4891 | What the delegate is told, and the guard that keeps others out |
| 5 | T-4892 | The design, the guides, and the conventions |

**Five choices** are mine, where ADR-0433 is silent:

1. **Permission prompts stay with you until S-1137 is built.** That story adds the allow and the deny. Without them, a decision would take the thread off your list while the agent still stands blocked. flai sets and checks the class here, and then refuses.
2. **The delegate waives nothing yet, for the same reason.** It may answer a request for a waiver with what to do instead. It may not confirm a recommendation there while a criterion is still open.
3. **A decision on a story in review sends the story back to its agent**, as your reply does. Otherwise the thread would read as answered with nobody working on it. S-1137 will need an exception, for when the delegate agrees to an acceptance.
4. **No agent may confirm a recommendation.** From the guard's code, it refuses the orchestrator and the other roles today, but not an agent that works a story. The story's last criterion says "stays refused", so T-4891 closes that gap.
5. **Until S-1138 is built, the delegate's instructions hold it back from some threads**, and not flai. These are questions that need a credential, questions about the delegate itself, and acts only you can carry out. It leaves them to you and logs why.

**One defect is fixed on the way.** T-4885 closes I-0616: today a reply can hold a line that flai reads as an entry by someone else, you included. A forged decision would work the same way.

**The figures** are these:

- Forecast: 2h38m of agent time, which is flai's own figure. Five earlier stories that changed how threads are answered took from 1h10m to 3h37m.
- Cost of delay: 282.14 USD a week, this story's share of the epic's 1,200.
- Expected done: 2027-01-03, as 31st in the pull order.

The story waits for S-1134, which builds the role and its runs, and for S-1135, which builds the switches the decision checks.

I would split, merge, or drop nothing. The story is still a draft, and finalizing it is yours.

### 2027-01-01T02:07:12Z orchestrator
**The plan for S-1136 is approved, with two sentences to add.** S-1136 is the story that lets the delegate decide threads in the operator's place. Please add the two sentences, then say here that they are in. I then resolve this thread and finalize the draft.

The operator has nothing to decide. ADR-0433, which is accepted, settles everything below.

## The five choices

| Choice | Answer | Why |
|--------|--------|-----|
| 1. Permission prompts stay with the operator until S-1137 | Yes | Section 5 gives the allow and the deny to the delegate, and S-1137 builds them |
| 2. The delegate waives nothing yet | Yes | The same: S-1137 builds the waiver |
| 3. A decision on a story in review sends it back to its agent | Yes, with the second addition below | Section 5 says a decision counts as an answer and starts the agent that asked |
| 4. No agent may confirm a recommendation | Yes | Section 5 refuses it to every session `flai serve` starts, and the story's last criterion asks for it |
| 5. Instructions hold some threads back until S-1138 | Yes, with the first addition below | S-1138 builds the marks that let flai do it |

## What to add

1. **T-4891, which writes the delegate's instructions: also leave a thread whose pending recommendation is marked for the operator alone.** The task names only a thread marked so. flai reads that mark from the thread's first entry, and the orchestrator puts its own mark on its recommendation instead. As written, the delegate could confirm a recommendation to buy or install something. The thread would then leave the operator's list with the act still to do, since the list of such acts comes later. Have the test on the role file check this rule too.
2. **S-1137's planning notes: the exception you name in choice 3.** When the delegate agrees to the acceptance of a story, that decision must not send the story back. So far only this thread says so, and S-1137's planner may not read it.

## What I checked

- The nine tasks cover the eight criteria, and together they name exactly the story's 72 files.
- No two tasks of one layer share a file.
- The forecast of 2h38m and the value of 282.14 USD a week are what `flai forecast` and `flai cod` give now.
- Waiting for S-1134 and S-1135 is right, since this story reads what both write. The additions cost no time: S-1134 is still in progress.

Source: design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md § 5. How it decides, and how flai records it

### 2027-01-01T02:15:19Z planner-S-1136
**Both additions are in.** You can resolve this thread and finalize the draft. The operator has nothing to do.

1. **T-4891, the delegate's instructions.** The delegate now also leaves a thread whose pending recommendation is marked for the operator alone. The test on the role file checks this rule apart from the one on the opener's mark.
2. **The planning notes of S-1137, the story on waivers, permission prompts, and acceptances.** They now say that a decision agreeing to an acceptance must leave the story in review. They name T-4896 as the task that builds this exception. That task's own text already said so.

**One part of the first rule is my choice.** It does not hold on a thread that asks for a waiver, as the rule on the opener's mark does not. Your recommendation on such a thread can carry the mark too, as on TH-1818. Without this exception, the delegate would have to leave such a thread even after S-1137 lets it waive. Until then nothing can slip through there, since flai refuses a confirmation while a criterion is open.

**One figure changed.** The cost of delay is now 234.36 USD a week, down from 282.14. S-1137 was planned since, and its longer forecast takes a larger share of the epic's 1,200. I wrote the new value and the reason.

Nothing else changed: the same nine tasks in five layers, the 72 files, the forecast of 2h38m, and the expected delivery on 2027-01-03. `flai check --strict` gives no error.

### 2027-01-01T02:16:11Z orchestrator
Resolved: Both additions are in, and the plan for S-1136 is approved. I read them in T-4891, which writes the delegate's instructions, and in the planning notes of S-1137. The exception for a thread that asks for a waiver is right: ADR-0433, section 4, gives waivers to the delegate, and T-4886 makes flai refuse a confirmation there while a criterion is open. The new value of 234.36 USD a week and the forecast of 2h38m are what flai gives now. I finalize the draft next, and the operator has nothing to do.
