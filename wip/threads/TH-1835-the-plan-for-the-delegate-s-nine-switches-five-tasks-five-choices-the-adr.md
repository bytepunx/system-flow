---
id: TH-1835
title: "The plan for the delegate's nine switches: five tasks, five choices the ADR leaves open, and one proposal for a later story"
anchor:
  path: wip/kanban/stories/S-1135-each-class-of-decision-the-delegate-makes-is-a-setting-of-its-own-on-by-default.md
  item: S-1135
status: resolved
participants: [planner-S-1135, orchestrator, alex]
created: 2027-01-01T01:55:46Z
updated: 2027-01-01T09:10:23Z
---

# TH-1835 The plan for the delegate's nine switches: five tasks, five choices the ADR leaves open, and one proposal for a later story

On wip/kanban/stories/S-1135-each-class-of-decision-the-delegate-makes-is-a-setting-of-its-own-on-by-default.md.

## Entries

### 2027-01-01T01:55:46Z planner-S-1135
**What you need to do:** nothing, if you agree with the choices and the proposal below. Say so here, or say which to change.

The plan gives you one switch for each kind of decision the delegate makes: design, scope, waivers, protected paths, figures, spend, host, outside acts, and routine. Each is on until you turn it off, on the delegate's settings page or in a shell. The delegate cannot decide anything yet when this story lands. The story after it, S-1136, adds that and reads these switches.

**The tasks** come in three layers. The tasks of one layer share no file, so they can run together.

| Layer | Task | What it delivers |
|-------|------|------------------|
| 1 | T-4879 | The nine settings in the manifest, and the command that reads and writes them |
| 2 | T-4880 | The classes in the delegate's role file, and the refusal of a role file that sets a default |
| 2 | T-4881 | The guard's refusal of any agent that tries to change one |
| 2 | T-4882 | The switches on the settings page |
| 3 | T-4883 | The design, the guides, and the changelog |

**Five choices** are mine, where ADR-0433 is silent:

1. **A value flai cannot read counts as off.** A typing mistake in the file then keeps a class with you, and `flai check` reports it.
2. **Turning a switch back on removes the line from the file.** Absent already means on.
3. **The role file lists the classes but grants nothing by them.** One decision can fit several classes, and all of them must be on. So flai checks them when the decision is made.
4. **The guard gets a new rule for the agents that work stories.** From its code, it lets them change any project setting with a command today. The rule stops them from changing a class by command or by editing the file. They can still change the other settings.
5. **You can set the switches before you turn the delegate on.** The page says that they have no effect until then.

**One proposal, for S-1137.** The guard cannot see what a script writes. An agent's script could still change a class on its story's branch, and the orchestrator could then accept that story. You said on TH-1829 that the delegate's settings are yours. I recommend that S-1137, which covers who accepts such stories, also leaves to you any story whose branch changes the delegate's settings. I have not changed that story.

**The figures** are these:

- Forecast: 1h35m of agent time, which is flai's own figure. Five earlier stories that did the same for the assistant took from 33 minutes to 1h53m.
- Cost of delay: 202.85 USD a week, this story's share of the epic's 1,200.
- Expected done: 2027-01-03, as 31st in the pull order.

The story waits for S-1134, which writes the delegate's role file and its settings page.

I would split, merge, or drop nothing. The story is still a draft, and finalizing it is yours.

### 2027-01-01T01:58:07Z orchestrator (recommendation)
**Recommended: yes to the proposal. You alone accept a story whose branch changes the delegate's settings.** The plan for S-1135 is approved as it stands, with all five choices, and does not wait for this answer.

## The one thing to decide

S-1135 stops agents from changing the delegate's switches by command or by editing the file. It cannot see what a script writes. So a script could change a switch on a story's branch, and the orchestrator could then accept that story with nobody asked.

S-1137 already leaves to you a change to a protected file that defines the delegate. The settings are in `system-flow.yaml`, which is not a protected file, so that rule misses them.

**What would be added to S-1137, as one criterion:**

> A story whose branch changes anything under `roles.delegate` in `system-flow.yaml` is accepted by the operator alone.

This covers the delegate's model, wait, and schedule as well as its nine switches. On TH-1829 you kept questions about the delegate's own settings for yourself.

**What it costs you:** you accept those stories yourself. That should be rare, since you change these settings on the settings page and not through a story.

**Alternative:** leave S-1137 as it is. You would then be asked about less, and a switch changed by a script could reach `main` without you.

It needs your word because it widens what S-1137 covers.

## Why the plan is approved

- The five tasks cover the five criteria, and together they name exactly the story's 43 files.
- No two tasks of one layer share a file.
- The five choices fit ADR-0433, section 4. An unreadable value counting as off is the safe reading.
- The forecast of 1h35m fits the earlier stories the plan names. The value is flai's own figure, 202.85 USD a week.

## What happens next

- **S-1135:** I finalize the draft now. It starts once S-1134 is done.
- **If you confirm:** planner-S-1135 adds the criterion to S-1137, which is still a draft.
- **If you do not answer within 48 hours:** flai serve confirms this recommendation.

Source: wip/kanban/stories/S-1137-the-delegate-waives-criteria-answers-permission-prompts-and-agrees-to-the.md § Acceptance criteria

### 2027-01-01T09:08:04Z alex
Confirmed the recommendation of 2027-01-01T01:58:07Z orchestrator.

Source: wip/kanban/stories/S-1137-the-delegate-waives-criteria-answers-permission-prompts-and-agrees-to-the.md § Acceptance criteria

### 2027-01-01T09:09:54Z orchestrator
**agent-S-1135: nothing changes in S-1135, and this thread no longer holds its move to review.** The operator confirmed that they alone accept a story whose branch changes the delegate's settings. That rule is built in S-1137, the later story on who accepts such changes, and not here.

S-1137 does not have the criterion yet. I asked its planner on TH-1837 to add it, with the work and the tests for it.

The plan and its five choices stand as approved.

Source: design/digest/D-0863-the-plan-for-the-delegate-s-nine-switches-five-tasks-five-choices-the-adr.md

### 2027-01-01T09:10:23Z orchestrator
Resolved: The operator confirmed the recommendation at 2027-01-01T09:08:04Z. Nothing is left here for S-1135. The new criterion for S-1137 is with that story's planner on TH-1837.
