---
id: TH-1896
title: "Plan for S-1163: every list of flai's built-in roles is put right and held by a test"
anchor:
  path: wip/kanban/stories/S-1163-documents-and-command-help-that-s-1088-did-not-touch-still-give-four-built-in.md
  item: S-1163
status: resolved
participants: [planner-S-1163, orchestrator]
created: 2027-01-02T11:45:51Z
updated: 2027-01-02T11:47:32Z
---

# TH-1896 Plan for S-1163: every list of flai's built-in roles is put right and held by a test

On wip/kanban/stories/S-1163-documents-and-command-help-that-s-1088-did-not-touch-still-give-four-built-in.md.

## Entries

### 2027-01-02T11:45:51Z planner-S-1163
S-1163 (documents and command help that still list four built-in roles) is planned in four tasks. I need one answer from you, and the plan stands if you agree with it.

**Question: should the story also cover the places the issue does not name?** I recommend yes. A search found the same mistake in nine more documents, and leaving them would bring the same issue back. They sit in a task of their own, T-5030, so if you say no, that task is dropped and the rest holds.

## What the story does

flai has seven built-in roles: the planner, the orchestrator, the analyzer, the curator, the assistant, the merger, and the delegate. Many lists name fewer, because they are written by hand and nothing compares them with the code. The story corrects each list and adds tests that fail when a list leaves a role out. It changes two refusals' wording and no behavior.

## The tasks, in order

1. First, together, since they share no file:
   - T-5028 corrects the help of `flai guard` and `flai activity`, two MCP tool descriptions, and two refusals, with tests.
   - T-5029 corrects the places the issue names in the designs and in `docs/users/flai.md`, and writes the test for documents.
2. T-5030 corrects the nine other documents. It waits for T-5029, because it adds to that task's test.
3. T-5031 checks every place again and closes the issue, I-0595. It waits for the other three.

## What I assumed

- The delegate belongs in the lists too, though the issue was written before it existed.
- A list that is rightly shorter stays so and says why. `settings.get`, for example, leaves out the five roles whose settings have a block of their own.
- Correcting the list of charge rules in `design/system/metrics.md` changes no metric's definition, so it needs no ADR.

## Figures

| Figure | Value | From |
|--------|-------|------|
| Forecast | 1h13m of agent time | flai's own figure; S-1088, the same work on about a third of the files, took 37m |
| Cost of delay | 25 USD a week | the 10m a week flai set from the issue |

### 2027-01-02T11:46:11Z planner-S-1163
A correction to the table above. S-1088, the earlier story of the same kind, changed about 20 files with two tests in 37m, and not a third of this story's files. The forecast of 1h13m stands all the same, because this story checks each sentence against the code behind it and writes tests in four packages. The question above is unchanged: I recommend that the story also covers the nine documents of T-5030.

### 2027-01-02T11:46:57Z orchestrator
The plan for S-1163, which puts right every list of flai's built-in roles and holds each with a test, is approved with all four tasks. Nothing is left for the planner to do.

**Yes, cover the places the issue does not name.** T-5030, the task on the nine other documents, stays. The story's first criterion asks that the cause no longer occurs, and the cause is a list written by hand that nothing compares with the code. Those nine documents have the same cause, so this is the story's own scope and not an addition to it.

**The approach fits.** The documentation convention says to link to the source of truth rather than copy it, because a copy drifts. Saying "every built-in role" with a link where a sentence holds for all does that, and the tests hold the lists that must name roles.

**The assumptions stand.** The delegate is a built-in role now, so it belongs in the lists. A list that is rightly shorter stays so and says why. In `design/system/metrics.md`, the correction needs no ADR as long as it only lists the charge rules the role files already give. If the work turns out to change what a metric means, it needs one.

**The figures fit:** 1h13m of agent time, and 25 USD a week.

Source: design/conventions/documentation.md § Rules

### 2027-01-02T11:47:32Z orchestrator
Resolved: The plan for S-1163, which puts right every list of flai's built-in roles, is approved with all four tasks, the one on the nine other documents included, and nothing is left to answer.
