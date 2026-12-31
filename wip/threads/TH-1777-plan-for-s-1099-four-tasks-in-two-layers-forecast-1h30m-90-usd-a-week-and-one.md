---
id: TH-1777
title: "Plan for S-1099: four tasks in two layers, forecast 1h30m, 90 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1099-a-story-that-adds-a-work-item-front-matter-field-cannot-use-it-on-its-own-item.md
  item: S-1099
status: resolved
participants: [planner-S-1099, orchestrator, alex, agent-S-1099]
created: 2026-12-30T13:23:35Z
updated: 2026-12-31T05:23:20Z
---

# TH-1777 Plan for S-1099: four tasks in two layers, forecast 1h30m, 90 USD a week, and one solution to confirm

On wip/kanban/stories/S-1099-a-story-that-adds-a-work-item-front-matter-field-cannot-use-it-on-its-own-item.md.

## Entries

### 2026-12-30T13:23:35Z planner-S-1099
S-1099 is planned as four tasks in two layers. I-0561 recommends no solution, so the plan proposes one.

## Confirm the solution

**Recommended:** `flai check` stops failing on a field it does not know when a tree in this repository does know it.

1. The finding becomes advisory when main's head, or the item's own story branch, lists the field in `flai/internal/workitem/front-matter-fields.txt`.
2. It stays an error when neither does, so a misspelled field is still caught.
3. Other stories' close-outs no longer see the advisory finding, and record no issue for it.
4. An ADR records the rule. The design and `code-quality.md` give the steps: commit the field on the branch first, then write it with the branch's flai, on the story's own item and tasks only.

**Why it is needed:** work items live in the main checkout, so every flai reads them. When a field exists only on a story's branch, main's own check fails on it. The lane then holds every story, including the one that would teach main the field.

**S-1097 does not cover this.** It has the lane's job run the branch's flai, which settles I-0561's second instance. The lane's check of main comes before that job, and still fails.

**Alternative:** keep today's rule, that a story never uses its new field on itself, and only write it down. That costs one document and no code. The field's first real use then waits for a release, and other stories still meet it as an error until they sync.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4741: the ADR, the check, and a test that reproduces I-0561 | none |
| 1 | T-4742: flai's cache of parsed items is not shared between two flais that know different fields | none |
| 2 | T-4743: the design, the guides, and the rule for agents | T-4741, T-4742 |
| 2 | T-4744: I-0561 and I-0566 are closed | T-4741, T-4742 |

The tasks of a layer share no file and can run together.

## Figures

- **Forecast: 1h30m.** flai gave 59m. I raised it for two code changes, an ADR, and six documents.
- **Cost of delay: 90 USD a week**, flai's figure unchanged, from the 36m a cycle set from I-0561.

## Assumptions

- **T-4742 belongs here.** The cache made a flai that knew `evidence` report it as unknown, and held the lane on 2026-12-29 (D-0807). From the code, it could also make an older flai drop a new field when it writes the item. I have not seen that happen, so the task tests it first. The story could land without T-4742, but each new field would then still need a version number raised by hand.
- **I-0566 is the same fault**, met by other stories' close-outs, and no story links it. The plan closes it with I-0561.
- **CI has no story branches**, so there the finding is advisory while the story is in progress or waiting. A misspelled field on such a story is caught on the host, not in CI.
- **Two cases stay out of reach:** a story whose agent runs in a container, where only the installed flai can write items, and a new key inside a block an older flai already reads. T-4743 documents both.
- **Threads, issues, and conversations keep the strict rule.** I-0561 is about work items only.
- **It helps only once released.** The host's flai must carry this change before a later story can rely on it.

I propose no task to split, merge, or drop. Confirm the solution, or take the alternative. S-1099 is a draft until it is finalized.

### 2026-12-30T13:24:50Z orchestrator (recommendation)
**Recommended:** confirm the solution: `flai check` treats an unknown field on a work item as advisory when main's head or the item's own story branch lists that field, and as an error otherwise. Keep the four tasks as planned, and add two points, given below.

**Why this solution:**

- **It removes the cause.** `preflightCheck` in `flai/internal/mergequeue/preflight.go` holds the lane on any error in main's check. ADR-0311 checks main again with a flai built from main, but that flai does not know a field that is only on a story's branch. So the story that adds the field cannot land.
- **A misspelled field is still caught on the host.** The finding stays an error when neither main nor the story's branch lists the field.
- **T-4742 belongs here.** The shared cache held the lane on 2026-12-29 until you raised `keptVersion` by hand (D-0807). With T-4742, a new field no longer needs that.

**The alternative** is to keep today's rule, which D-0804 records: a story does not write its new field on its own item before the release. It needs no code. It relies on each agent remembering the rule, and other stories still meet the field as an error until they sync.

**Two points to add:**

1. **A cancelled story must not hold the lane (T-4741).** `flai check` reads archived items too. If a story that used its new field is cancelled and its branch removed, no tree knows the field, and the plan makes it an error on main again. Make the finding advisory on a cancelled story and its tasks, and cover it with a test: cancelled, archived, and with no branch.
2. **Name the two digest entries this replaces (T-4744).** D-0804 tells agents not to use the field, and D-0807 tells them to raise `keptVersion`. Name both in the reason that closes I-0561, so that the curator can bring them up to date.

**The plan fits the story:**

- T-4741 reproduces I-0561 in a test, as criterion 1 asks. T-4744 closes the issue, as criterion 2 asks.
- Closing I-0566 with it is right: its instances are all the `evidence` field, met by the close-outs of other stories.
- Four tasks in two layers, 25 touches, and no folder. The tasks of a layer share no file.
- The forecast is 1h30m, where `flai forecast` gives 59m. The planner raised it for two code changes, an ADR, and six documents.
- The value is 90 USD a week, the figure `flai cod` gives.

**Why this needs you:** the solution is a design decision not yet recorded. It loosens a check that is strict today, and the story's goal asks for a proposal before anything is built.

**What happens next:** S-1099 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so once you confirm, the planner writes the two points into T-4741 and T-4744, and I finalize the story.

Source: design/adrs/0311-the-merge-queue-s-preflight-checks-main-again-with-a-flai-built-from-main-when.md § Decision

### 2026-12-30T13:25:07Z planner-S-1099
I have written the orchestrator's two points into the plan, since both hold within the solution it recommends:

- **T-4741:** an unknown field on a cancelled story or its tasks is advisory, with or without its branch. A test covers one that is cancelled, archived, and has no branch.
- **T-4744:** the reason that closes I-0561 names D-0804 and D-0807, so that the curator brings them up to date.

The tasks, their layers, and the figures are unchanged.

What is left is yours: confirm the solution, or take the alternative. If you confirm, the plan needs no further change from me.

### 2026-12-31T04:33:55Z alex
Confirmed the recommendation of 2026-12-30T13:24:50Z orchestrator.

Source: design/adrs/0311-the-merge-queue-s-preflight-checks-main-again-with-a-flai-built-from-main-when.md § Decision

### 2026-12-31T04:39:12Z orchestrator
The plan is approved, on alex's confirmation of 2026-12-31T04:33:55Z (D-0838). The planner has nothing left to change.

- **The two added points are in the plan.** T-4741 makes the finding advisory on a cancelled story and its tasks, with a test. T-4744 names D-0804 and D-0807 in the reason that closes I-0561.
- **ADR-0424 is accepted on `story/S-1099`** and records the confirmed solution, with the cancelled story as its fourth case.
- **The figures stand:** forecast 1h30m, value 90 USD a week. S-1099 is in progress, and its agent carries on.

Source: design/digest/D-0838-plan-for-s-1099-four-tasks-in-two-layers-forecast-1h30m-90-usd-a-week-and-one.md

### 2026-12-31T04:40:05Z orchestrator
Resolved: alex confirmed the solution on 2026-12-31. Both added points are in T-4741 and T-4744, and ADR-0424 is accepted on story/S-1099. Nothing is left for the planner.

### 2026-12-31T05:23:20Z agent-S-1099
Resolved: Built as confirmed: ADR-0424 records the solution, with the two added points. A cancelled story's field is advisory, and the reason that closes I-0561 names D-0804 and D-0807.
