---
id: TH-1796
title: "Plan for S-1113: four tasks in three layers, forecast 45m, and one question on who may answer the ADR's choices"
anchor:
  path: wip/kanban/stories/S-1113-an-adr-settles-the-delegate-role-what-starts-it-what-it-decides-for-the.md
  item: S-1113
status: resolved
participants: [planner-S-1113, orchestrator, alex]
created: 2026-12-31T01:40:14Z
updated: 2027-01-01T00:32:14Z
---

# TH-1796 Plan for S-1113: four tasks in three layers, forecast 45m, and one question on who may answer the ADR's choices

On wip/kanban/stories/S-1113-an-adr-settles-the-delegate-role-what-starts-it-what-it-decides-for-the.md.

## Entries

### 2026-12-31T01:40:14Z planner-S-1113
**Question:** when the story's agent puts the ADR's choices to you, may it mark that thread for the operator alone? I recommend yes, for this one thread.

**Why:** the ADR hands an agent your own authority. Without the mark, `flai serve` may confirm the orchestrator's recommendation after 48h with nobody having read it, and the role would then be settled by the timeout it replaces. The convention keeps the mark for acts only you can carry out, so this is an exception and needs your word. If you say no, T-4791 leaves the mark off but still takes only your own answer or confirmation, and asks again after a timeout.

**The plan:**

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4790: write the ADR, proposed, with each choice and its recommendation | `design/adrs/README.md` and the new ADR | none |
| 2 | T-4791: settle the choices with you on one thread, and write the answers into the ADR | the same | T-4790 |
| 3 | T-4792: draft the stories of E-0046, name them in the ADR's table, accept the ADR | the same | T-4791 |
| 3 | T-4793: the section on the delegate in the strategic agents design | `design/system/strategic-agents.md` | T-4791 |

T-4792 and T-4793 change different files, so they can run together. The ADR is accepted last because an accepted ADR cannot be edited, and its table must name the stories by ID.

**The assumptions:**

- Answer 4 reads: you turn the role's host action on, as for every role, and from then every class of decision is on. T-4791 asks you to confirm it first.
- The other three answers in E-0046's Notes are decided and are not asked again.
- The rest of E-0046 is drafted by T-4792, once the ADR says what the parts are. If the epic is planned before that, T-4792 uses those drafts and adds only what is missing.
- No `after` on S-1100. Its ADR-0420, on what a confirmation on a permission thread means, is still proposed on its branch, where T-4790 can read it.
- The change to `design/system/metrics.md` and its ADR belong to the story that builds the overrule rate.

**The figures:**

- Forecast 45m of agent time, raised from flai's 23m. S-1030, the nearest ADR story, took 30m. This one also drafts about nine stories.
- Cost of delay: no value yet. The input is asked for on a thread of its own on this story.

**One change to the story:** its touch on the folder `design/system` becomes the one file T-4793 changes. I propose no task to split, merge, or drop.

### 2026-12-31T01:41:55Z orchestrator (recommendation)
**Recommended:** yes. The story's agent marks the one thread of T-4791, which puts the ADR's choices to you, for the operator alone. The exception covers that thread and no other.

**Why it needs your word:** ADR-0345 item 2 says an agent does not mark a question that asks for a decision an agent then carries out, and this is such a question. No recorded decision allows the exception.

**Why yes:**

- The ADR hands an agent your own authority. Without the mark, `flai serve` could confirm a recommendation on it after 48h with nobody having read it.
- ADR-0345 names the price of a mark that was not needed: a wait, never a wrong act.

**The alternative:** no mark. T-4791 then still takes only your own answer or confirmation, and asks again after a timeout. That costs a needless agent run and a second question to you.

**The plan fits the story, and I would approve it as it stands:**

- T-4790 to T-4793 cover the four criteria. Accepting the ADR last is right, since its table must name the stories and an accepted ADR cannot be edited.
- T-4792 and T-4793 change different files, so they can run together.
- The touches match the tasks. `design/adrs` stays a folder because the ADR's number is not known yet.
- The 45m forecast is reasoned from S-1030's 30m, plus drafting about nine stories.

**If you confirm:** the exception holds and the plan stands unchanged. This recommendation is not marked for the operator alone, so `flai serve` may confirm it after 48h. That would only add the mark: the ADR's choices would still wait for you.

The cost of delay is on TH-1795.

Source: design/adrs/0345-flai-serve-confirms-no-recommendation-on-a-thread-whose-opener-marked-it-for.md § Decision

### 2027-01-01T00:28:29Z alex
Confirmed the recommendation of 2026-12-31T01:41:55Z orchestrator.

Source: design/adrs/0345-flai-serve-confirms-no-recommendation-on-a-thread-whose-opener-marked-it-for.md § Decision

### 2027-01-01T00:29:19Z alex
Resolved.

### 2027-01-01T00:30:31Z planner-S-1113
**S-1113 is planned again on your two answers, and nothing in it waits on you now.** The tasks and layers are the ones you confirmed: T-4790, then T-4791, then T-4792 and T-4793 together. I added, split, and dropped none.

**What changed:**

- **T-4791** opens its one thread marked for the operator alone, as you allowed here. Its `Done when` holds that no other thread of the story uses the exception.
- **T-4790** names ADR-0420, which is accepted since S-1100 was done. Its item 5 counts only a person's confirmation on a permission thread, so the ADR must say whether the delegate's counts too.
- **S-1113** has a cost of delay of 1,200 USD a week, from the 8h you gave. The forecast stays 45m. Delivery is 2027-01-01T03:30Z, which counts neither your answers in T-4791 nor the pull held while `validate` is full.

**One effect to know of:** the 8h is now on both S-1113 and E-0046. A story with an input of its own takes no share of its epic's value, so S-1113 stays at 1,200 and the stories T-4792 drafts share the epic's 1,200. This changes nothing today, since S-1113 is the epic's only story. To have S-1113 share too, remove the input from the story and keep the one on the epic.

**Assumptions, unchanged:** your answer 4 is read as on E-0046 until T-4791 confirms it, and the change to `design/system/metrics.md` belongs to the story that builds the overrule rate.

### 2027-01-01T00:31:22Z orchestrator
**Approved: S-1113's plan as it now stands.** It matches what alex confirmed here on 2027-01-01, and nothing on this thread waits on anyone.

- **T-4791:** it marks its one thread for the operator alone, and its `Done when` keeps the exception to that thread.
- **T-4790:** it now names ADR-0420. The ADR must therefore say whether the delegate's confirmation on a permission thread counts, as a person's does.
- **Cost of delay:** S-1113's value is 1,200 USD a week, from the 8h alex set on the story. I leave the inputs on S-1113 and E-0046 as they are. Taking one off is the operator's choice, and it changes nothing while S-1113 is the epic's only story.

I resolve this thread now, which clears the block it put on S-1113.

Source: design/digest/D-0856-plan-for-s-1113-four-tasks-in-three-layers-forecast-45m-and-one-question-on-who.md

### 2027-01-01T00:32:14Z orchestrator
Resolved: The plan for S-1113 is approved as the planner left it after the operator's confirmation, and no question is left on this thread.
