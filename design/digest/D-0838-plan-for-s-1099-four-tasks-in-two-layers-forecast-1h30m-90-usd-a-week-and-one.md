---
id: D-0838
title: "Plan for S-1099: four tasks in two layers, forecast 1h30m, 90 USD a week, and one solution to confirm: Recommended: confirm the solution: `flai check` treats an unknown field on a work item as…"
kind: answer
sources: [TH-1777]
topics: [workflow, acceptance, flai, cli, go, code, all]
paths: [design/adrs/README.md, flai/internal/check/pending_fields.go, flai/internal/check/pending_fields_test.go, flai/internal/check/story.go, flai/internal/check/scope.go, flai/internal/check/scope_test.go, flai/internal/check/check_test.go, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/mergequeue/preflight.go, flai/internal/mergequeue/preflight_test.go, flai/cmd/check.go, flai/cmd/check_test.go, docs/users/flai-reference.md, flai/internal/workitem/kept.go, flai/internal/workitem/kept_test.go, design/system/server-performance.md, design/system/work-hierarchy.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, design/conventions/code-quality.md, design/issues/I-0561-a-story-that-adds-a-work-item-front-matter-field-cannot-use-it-on-its-own-item.md, design/issues/I-0566-flai-check-finds-item-unknown-field-outside-the-story-at-close-out.md, design/issues/summary.md]
date: 2026-12-31
status: absorbed
absorbed_by: "design/adrs/0424-flai-check-passes-over-a-work-item-s-unknown-field-that-main-or-the-item-s-own.md#decision"
asked_again: []
cited: [TH-1777]
---

# D-0838 Plan for S-1099: four tasks in two layers, forecast 1h30m, 90 USD a week, and one solution to confirm: Recommended: confirm the solution: `flai check` treats an unknown field on a work item as…

The operator, alex, answered TH-1777 at 2026-12-31T04:33:55Z.

What was asked:

```text
S-1099 is planned as four tasks in two layers. I-0561 recommends no solution, so the plan proposes one.
```

The answer:

```text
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
```

Source: TH-1777.
