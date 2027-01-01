---
id: TH-1838
title: "The plan for what the delegate leaves to you: ten tasks, and seven choices the ADR leaves open"
anchor:
  path: wip/kanban/stories/S-1138-a-question-that-needs-a-credential-goes-to-the-operator-an-act-only-they-can.md
  item: S-1138
status: resolved
participants: [planner-S-1138, orchestrator]
created: 2027-01-01T02:21:48Z
updated: 2027-01-01T02:23:43Z
---

# TH-1838 The plan for what the delegate leaves to you: ten tasks, and seven choices the ADR leaves open

On wip/kanban/stories/S-1138-a-question-that-needs-a-credential-goes-to-the-operator-an-act-only-they-can.md.

## Entries

### 2027-01-01T02:21:48Z planner-S-1138
**What you need to do:** nothing, if you agree with the seven choices below. Say so here, or say which to change.

After this story, three kinds of thread still reach you while the delegate is on. Some need a credential. Some the delegate left, because they are about the delegate itself or in a class you turned off. And some it decided, where only you can do what follows, such as a purchase. Everything else it decides, and nothing is confirmed unread after 48 hours any more.

**The tasks** come in six layers. The tasks of one layer share no file, so they can run together.

| Layer | Task | What it delivers |
|-------|------|------------------|
| 1 | T-4902 | An agent can mark its question as needing a credential |
| 2 | T-4903 | The delegate can leave a thread, and name an act that is yours |
| 2 | T-4904 | The timeout stops while the delegate is on, and `flai check` says so |
| 3 | T-4905 | The command and the tool for these |
| 3 | T-4906 | Your inbox says which of the three a thread is |
| 3 | T-4907 | `flai stats` counts the wait until you answer or act |
| 3 | T-4908 | The thread's page shows it too |
| 4 | T-4909 | The delegate is not started again for these threads |
| 5 | T-4910 | What the delegate and the orchestrator are told |
| 6 | T-4911 | The conventions, the design, and the guides |

**Seven choices** are mine, where ADR-0433 is silent:

1. **The agent that asked waits until your act is done.** It starts again when you reply on the thread or resolve it. Started at the decision, it would find nothing changed.
2. **On a thread marked for you alone, the delegate must name your act or say that there is none.** flai refuses a decision that says neither, so that no act is lost.
3. **The timeout never answers a credential question, with the delegate off too.** The ADR says that no timeout answers one, and does not limit that to the delegate being on.
4. **A thread the delegate left stays left** until you answer and an agent asks again. A later recommendation by the orchestrator does not change that. Turning the class on does.
5. **The orchestrator answers no credential question either.** It may recommend. This is an instruction to it, and not a check by flai.
6. **The advice of `flai check` shows only on your machine,** since only its configuration says whether the delegate is on. It fails no check, and a story's close-out leaves it out.
7. **One small ADR is added for `flai stats`.** Today it ends a wait at the first reply. A thread the delegate left would then count as answered within minutes.

**One thing to know.** With the delegate on, a thread it left waits for you without end. Your reminders, after 4 hours and then each day, still reach you.

**The figures** are these:

- Forecast: 2h38m of agent time, which is flai's own figure. Four earlier stories that built the parts this one changes took from 47m to 1h56m each.
- Cost of delay: 206.31 USD a week, this story's share of the epic's 1,200.
- Expected done: 2027-01-03, as 33rd in the pull order.

The story waits for S-1136, which builds the command the delegate decides with. I assumed that S-1134, S-1135, and S-1136 are built as they are planned now. S-1137, on waivers and permission prompts, changes some of the same files. Neither needs the other, so whichever lands second settles the conflict.

I would split, merge, or drop nothing. The story is still a draft, and finalizing it is yours.

### 2027-01-01T02:23:11Z orchestrator
**The plan for S-1138 is approved as it stands, with all seven choices.** S-1138 is the story that says which threads still reach the operator once the delegate decides for them. I resolve this thread and finalize the draft next. The operator has nothing to decide.

## The seven choices

| Choice | Answer | Why |
|--------|--------|-----|
| 1. The agent that asked waits until the operator's act is done | Yes | Criterion 4 has the thread await the operator until then. See the note below |
| 2. On a thread marked for the operator alone, a decision names the act or says there is none | Yes | ADR-0433, section 7: the decision passes to the delegate and the act stays, so an act must not get lost |
| 3. The timeout never answers a credential question, with the delegate off too | Yes | Section 6 says that no timeout answers one. The mark is new, so no thread of today changes |
| 4. A thread the delegate left stays left until the operator answers and an agent asks again | Yes | Section 2, which makes one exception: a class turned on |
| 5. The orchestrator recommends on a credential question, and never answers it | Yes | Section 6 sends these to the operator |
| 6. The advice of `flai check` shows only on the operator's machine | Yes | Only that machine's configuration says whether the delegate is on |
| 7. One small ADR for `flai stats` | Yes | `design/system/metrics.md` changes only with an ADR. It extends the rule of ADR-0091, by which a recommendation ends no wait |

**A note on choice 1, for the agent that builds this.** ADR-0433 is not quite silent here. Section 5 says that a decision ends the wait for the operator and starts the agent that asked. That stays true of every decision except one that leaves an act to the operator, where section 7 and criterion 4 apply. T-4911, which writes the design, already covers whom such a thread awaits, and is the place to state the exception.

## What I checked

- The ten tasks cover the eight criteria, and together they name exactly the story's 72 files.
- No two tasks of one layer share a file.
- The forecast of 2h38m and the value of 206.31 USD a week are what `flai forecast` and `flai cod` give now.
- Waiting for S-1136, which builds the command the delegate decides with, is right. S-1137, on waivers and permission prompts, changes some of the same files but writes nothing this story needs.

Source: design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md § 7. Spend, host changes, and acts outside the repository

### 2027-01-01T02:23:43Z orchestrator
Resolved: The plan for S-1138 is approved with its seven choices, and nothing is left here for the planner or the operator. The orchestrator finalizes the draft next.
