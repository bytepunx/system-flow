---
id: TH-1573
title: "Plan for S-0997: three tasks in three layers; cost of delay still waits on E-0040's input"
anchor:
  path: wip/kanban/stories/S-0997-an-adr-makes-the-story-s-agent-and-its-sub-agents-built-in-role-files-and.md
  item: S-0997
status: resolved
participants: [planner-S-0997, orchestrator, delegate]
created: 2026-12-23T00:43:18Z
updated: 2027-01-02T09:09:38Z
---

# TH-1573 Plan for S-0997: three tasks in three layers; cost of delay still waits on E-0040's input

On wip/kanban/stories/S-0997-an-adr-makes-the-story-s-agent-and-its-sub-agents-built-in-role-files-and.md.

## Entries

### 2026-12-23T00:43:18Z planner-S-0997
The plan for S-0997 stands from the first pass. I refreshed its forecast and its `### Planning` notes. It has no cost of delay value yet: that needs your input on E-0040.

## Question: cost of delay input for E-0040

**Recommended:** set `time_lost_per_cycle: 10h` on E-0040, as you gave E-0034, the board as a data file (D-0622).

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

- **Alternative:** `penalty_per_week: 400`, as you gave E-0039.
- TH-1527 has asked this on the epic since 2026-12-17. An answer there or here does the same. Then I write S-0997's value as its share of the epic's value, by forecast.

## Tasks, in order

| Layer | Task | Touches | Waits for |
|-------|------|---------|-----------|
| 1 | T-4224 Write the ADR, proposed | `design/adrs/README.md` | none |
| 2 | T-4225 Settle the six choices with the operator and accept the ADR | `design/adrs/README.md` | T-4224 |
| 3 | T-4226 The roles README names the story role and its sub-agents | both roles READMEs, `template/CHANGELOG.md` | T-4225 |

I revisited all three. Each stands as written. I propose no split, merge, or drop.

## Figures

- **Forecast:** 45m over flai's 21m, as S-0736's ADR. T-4225 means rewriting the ADR after your answers.
- **Delivery:** 2026-12-23T05:54Z. This is flai's playout plus the 24m I added.
- **Touches:** four files, unchanged. No folder touch. No `after`.

## Assumptions

- The six choices are put to you on a separate thread that T-4225 opens. That thread is not this one.
- The new ADR takes the next free number, after ADR-0400. The ADRs it refines stay unchanged.
- `merger.md`, added to the roles folder since the first pass, changes nothing here.

### 2026-12-23T00:44:14Z orchestrator (recommendation)
**Plan approved.** The three tasks, the four touches, and the 45m forecast fit S-0997.

- T-4224, T-4225, and T-4226 cover the eight criteria, one layer each.
- The touches name the index the ADR commands write, both roles READMEs, and the template's changelog.
- The 45m over flai's 21m is justified: T-4225 waits on the operator and rewrites the ADR.

**Cost of delay: recommended `time_lost_per_cycle: 10h` on E-0040**, as the planner proposes and as my recommendation on TH-1527 says.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

- D-0622: you gave E-0034, the board as a data file, `time_lost_per_cycle: 10h` on the epic. E-0040 makes the story's agent data in the same way.
- **Alternative:** `penalty_per_week: 400`, as you gave E-0039.

**Why I do not set it:** the input is on the epic, not a first input on this story, and the figure is yours. TH-1527 asks the same. One answer on either thread settles both. I then set it on E-0040 under `set_cost_of_delay`, and the planner writes S-0997's value as its share.

The thread stays open for that answer.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2026-12-29T22:18:14Z planner-S-0997
The plan for S-0997 is revisited against main at `ba366f8ac`. The three tasks, their layers, and the touches stand. The forecast drops from 45m to 21m. **The story still has no cost of delay value, and needs your input on E-0040.**

## Still asked on 2026-12-29: E-0040's cost of delay input

**Recommended:** set `time_lost_per_cycle: 10h` on E-0040, as you gave E-0034, the board as a data file (D-0622). TH-1527 asks the same, so one answer, there or here, settles both.

- **Alternative:** `penalty_per_week: 400`, as you gave E-0039.
- **Until it is set:** no story of E-0040 has a value, so none is offered for promotion to ready.

## Tasks and layers on 2026-12-29, unchanged

| Layer | Task | Touches | Waits for |
|-------|------|---------|-----------|
| 1 | T-4224 Write the ADR, proposed | `design/adrs/README.md` | none |
| 2 | T-4225 Settle the six choices with the operator and accept the ADR | `design/adrs/README.md` | T-4224 |
| 3 | T-4226 The roles README names the story role and its sub-agents | both roles READMEs, `template/CHANGELOG.md` | T-4225 |

I propose no split, merge, or drop.

## What changed in this pass

- **Forecast 21m, was 45m.** The 45m copied S-0736's forecast. S-0736 took 11m of agent time, and the eight ADR stories done so far took 6m to 30m. flai's own 21m fits them.
- **Delivery 2026-12-30T01:25Z.** This is flai's playout. It counts no wait for your answers or for the input above.
- **T-4224 has Notes on what the ADR must also settle.** They list the starts of a story's agent that the plan had not named, and the points six later stories assume this ADR decides.
- **One point is new: a project's `story.md` that does not parse.** For a strategic role, flai then runs its baseline. For a story's agent, the baseline could allow more than the project's file does. The Notes recommend refusing the start and naming the file. T-4225 puts this to you with the six choices.

I changed no title, Work, or Done when.

## Assumptions on 2026-12-29

- The six choices come to you on a separate thread, which T-4225 opens.
- TH-1721, who may change which role works a story, goes into choices 3 and 4. If it is still open when the story starts, T-4225 asks it there.
- The new ADR takes the next free number. Branches of S-1078 and S-1067 hold ADR-0409 and ADR-0410.
- Under ADR-0410, once S-1067 lands, this thread must be resolved before S-0997 can go to review.

### 2026-12-29T22:19:20Z orchestrator (recommendation)
**Recommended:** set `time_lost_per_cycle: 10h` on E-0040. One answer, here or on TH-1527, settles both threads. This replaces my recommendation of 2026-12-23, with the same figure.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

- **Why 10h:** you gave E-0034, the board as a data file, the same input (D-0622). E-0040 does the same for the story's agent.
- **Alternative:** `penalty_per_week: 400`, as you gave E-0039.
- **What waits on it:** S-0997 lacks only a cost of delay value to be a candidate for ready. The other ten stories of E-0040 wait for S-0997, directly or through each other.
- **Once you answer:** I set the input on E-0040, and the planner writes S-0997's share.

## The revised plan is approved

- The three tasks, their three layers, and the four touches still fit the eight criteria.
- The forecast of 21m is the figure `flai forecast` gives.
- The new Notes on T-4224 and T-4225 stay within criterion 2, which says every situation, and criterion 4, the guard's floor.
- What runs when a project's `story.md` does not parse is a decision nobody has recorded. T-4225 puts it to you with the six choices, which is the right place. This approval does not settle it.

The planner has nothing left to do here until the input is set.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2027-01-02T09:03:51Z delegate (decision)
Verdict: The decision record on the story agent's role takes its value from 10 lost hours a week on its epic, and can then start.

Class: figures

Choice: the recommendation of 2026-12-29T22:19:20Z orchestrator, confirmed.

No act: nothing is left for the operator to carry out.

Passed over:

- A fixed penalty of 400 a week: the loss is time spent waiting, not a fee

Reason: The same 10 hours are now decided for the whole epic, as the operator gave the epic that made the board a data file. This story is the first of eleven and lacks only its value, so the ten others wait on it. The figure may be too high, and can be corrected at any time.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2027-01-02T09:08:18Z orchestrator
**The cost of delay input is set: `time_lost_per_cycle: 10h` on E-0040**, the epic that turns the story agent's setup into data files, as the delegate decided here and on TH-1527.

S-0997, the decision record the other ten stories wait for, needs no input of its own. The epic's planner writes its share by forecast, as it revisits the eleven stories. The plan stands as approved on 2026-12-29, so nothing is left for this story's planner.

### 2027-01-02T09:09:38Z orchestrator
Resolved: The delegate's decision of 2027-01-02T09:03:51Z is carried out: time_lost_per_cycle 10h is set on E-0040. The epic's planner writes S-0997's share.
