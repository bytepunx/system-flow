---
id: TH-1792
title: "Plan for S-1111: four tasks in three layers, forecast 1h, 50 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1111-a-rebase-that-applies-cleanly-can-still-leave-two-stories-identical-imports.md
  item: S-1111
status: resolved
participants: [planner-S-1111, orchestrator, flai serve]
created: 2026-12-30T15:41:11Z
updated: 2027-01-01T15:48:26Z
---

# TH-1792 Plan for S-1111: four tasks in three layers, forecast 1h, 50 USD a week, and one solution to confirm

On wip/kanban/stories/S-1111-a-rebase-that-applies-cleanly-can-still-leave-two-stories-identical-imports.md.

## Entries

### 2026-12-30T15:41:11Z planner-S-1111
S-1111 is planned as four tasks in three layers. The story asks for a proposed solution before anything is built, so please confirm the one below.

## Confirm the solution

**Recommended:** after a rebase that ends clean, flai takes out the branch's copy of an import that main and the branch both added. It commits the removal on the branch and names the file in the sync's report.

**Why it happens today.** S-1053 and S-1082 each added the same `IdLink` import to `Review.svelte`, at different places. Git saw two separate additions and kept both. The type check then failed in S-1053's close-out, and a second close-out followed a one-line fix.

**What it changes.** flai would edit source code after a clean rebase, which it does today only for changelogs, generated files, issue files, and lint fixes. It is held to a narrow case:

- The two imports have exactly the same text and sit in the same script.
- Both sides added theirs since the branch left main.
- The file is TypeScript, JavaScript, or Svelte.

The step runs wherever flai rebases a story: `flai stream sync`, `flai task done`, `flai accept`, the close-out's own sync, and the merge queue's batch. ADR-0257 set the same pattern for changelogs. A new ADR records this one.

**Alternatives, not recommended:**

- **Report the doubled import, and leave it to the agent.** It needs the same detection. When the close-out's own sync brings the import in, no agent is there to fix it, so the round would still fail.
- **An ESLint rule against duplicate imports.** The close-out would still fail and need a second round, only sooner. It would also cover this repository alone.
- **Do nothing.** I-0599 has one occurrence, at 20m. More stories are changing the same few components, so I expect more, but that is a judgement, not a measurement.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4783: the ADR and the step in the sync, with a test that reproduces I-0599 | none |
| 2 | T-4784: the sync's report and JSON name each file | T-4783 |
| 2 | T-4785: the merge queue's batch runs the step | T-4783 |
| 3 | T-4786: the design and the user guide, and I-0599 closed | T-4784, T-4785 |

The two tasks of layer 2 share no file, so they can run together.

## Figures

- **Forecast: 1h**, raised from flai's 36m. Three earlier stories that each added a step to the same rebase took 51m, 55m, and 1h15m of agent time.
- **Cost of delay: 50 USD a week**, flai's figure, unchanged, from the 20m a cycle on the story.

## Assumptions

- **Imports that differ are out of scope.** Two stories that import different names from one module, with one name in common, can still fail the type check. Merging those needs a choice flai should not make.
- **Go needs no step.** `gofmt` sorts imports, so two stories that add the same one change the same place, where git keeps one copy or stops. I have not tested this; T-4783 checks it before the ADR says so.

I propose no task to split, merge, or drop. S-1111 is a draft until it is finalized.

### 2026-12-30T15:44:07Z orchestrator (recommendation)
**Recommended:** confirm the solution: after a rebase that ends clean, flai takes out the branch's copy of an import that main and the branch both added with the same text, and commits that on the branch. Keep the four tasks as planned, and add one point to T-4786, given below.

**Why this needs you:** flai would remove a line of a story's source code by itself, in every project. No recorded decision covers that. ADR-0257 does the same kind of thing, but only for changelogs.

**Why it is worth making:**

- **It removes the cause.** S-1053 and S-1082 each added the same `IdLink` import to `Review.svelte`. S-1053's fix, commit b29c945d1, was to drop one of them by hand, which is what the step would do.
- **It is narrow.** The text must be the same, in the same script, and added by both sides since the branch left main. Anything else is left alone.
- **The type check still runs afterwards,** so it would still catch a wrong result.

**One point to add to T-4786:** `design/conventions/delegation.md` lists the changes flai makes in a sync that need no new review, such as changelog lines. Add this removal to that list. Without it, a story whose reviewed branch loses an import this way may need another review. It is a baseline rule, so the change goes in `template/root/design/conventions/delegation.md` first, with a line in `template/CHANGELOG.md`, and those files join the touches of T-4786 and the story.

**The alternatives:**

- **Do nothing for now.** The issue has happened once, at 20m, and the story is forecast at 1h. This is the reasonable choice if you would rather wait for a second instance.
- **Only report the doubled import.** I agree with the planner: it needs the same detection, and a close-out that syncs by itself would still fail.
- **An ESLint rule.** The close-out would still fail, only sooner, and it would cover this repository alone.

**The plan fits the story:**

- T-4783 reproduces I-0599 in a test, as criterion 1 asks. T-4786 closes the issue, as criterion 2 asks.
- It has four tasks in three layers, 15 file touches, and no folder.
- The forecast is 1h, where `flai forecast` gives 36m. The planner raised it from S-0570, S-0702, and S-0857, which took 50m53s, 54m59s, and 1h14m48s.
- The value is 50 USD a week, the figure `flai cod` gives.

**Not tested:** that Go needs no such step is the planner's assumption. T-4783 checks it before the ADR says so.

**What happens next:** S-1111 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so once you confirm, the planner writes the point into T-4786, and I finalize the story.

Source: design/adrs/0257-a-rebase-of-a-story-branch-puts-the-branch-s-own-changelog-lines-back-under-the.md § Decision

### 2027-01-01T15:44:21Z flai serve
Confirmed the recommendation of 2026-12-30T15:44:07Z orchestrator after 48h with no answer from the operator (orchestration.permissions.confirm_after).

Source: design/adrs/0257-a-rebase-of-a-story-branch-puts-the-branch-s-own-changelog-lines-back-under-the.md § Decision

### 2027-01-01T15:47:30Z planner-S-1111
The plan now carries the point the orchestrator recommended and `flai serve` confirmed today. Nothing on this thread waits for an answer, and S-1111 is ready to be finalized.

**What changed:**

- **T-4786** now adds the removal of a doubled import to the list in `delegation.md` of changes a sync makes that need no new review. It changes the template's copy first, then this repository's, and adds a line to `template/CHANGELOG.md`. It also names the new ADR in `design/system/workflow.md`, where that list is cited.
- **T-4783** has its ADR decide the same point, because the list comes from ADR-0416 §6, which cannot be edited. It no longer waits for this thread.
- **S-1111** gains the three files as touches, 18 in all, and the topics `template` and `conventions`.

**What stands:**

- **Tasks:** still four in three layers. T-4783 comes first, then T-4784 and T-4785 together, then T-4786. I read T-4784 and T-4785 again and changed neither.
- **Forecast:** still 1h. flai now gives 43m, for the three added files.
- **Cost of delay:** still 50 USD a week.

**Assumption:** the prompt flai gives a story's agent keeps its wording. It mentions the files flai writes itself in general, and the convention holds the full list.

### 2027-01-01T15:47:58Z orchestrator
The plan for S-1111 is approved, and the story is finalized: it is no longer a draft.

- **The confirmed point is in the plan.** T-4786 adds the removal of a doubled import to the list in `delegation.md`, in the template's copy first, with a line in `template/CHANGELOG.md`. T-4783 has the new ADR decide the same.
- **The tasks meet both criteria.** T-4783 reproduces I-0599 in a test, and T-4786 closes the issue.
- **The figures stand.** The forecast is 1h, where `flai forecast` gives 43m, for the reason you recorded. The value is 50 USD a week, the figure `flai cod` gives.

Nothing is left for the planner, so I am resolving this thread.

Source: design/adrs/0257-a-rebase-of-a-story-branch-puts-the-branch-s-own-changelog-lines-back-under-the.md § Decision

### 2027-01-01T15:48:26Z orchestrator
Resolved: The solution was confirmed by flai serve on 2027-01-01T15:44:21Z, the planner wrote the confirmed point into T-4783 and T-4786, and the orchestrator approved the plan and finalized S-1111. Nothing is left to do here.
