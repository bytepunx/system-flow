---
id: TH-1789
title: "Plan for S-1108: S-1016 already fixed I-0504; two tasks add a short test and close the issue, forecast 14m, 3.25 USD a week"
anchor:
  path: wip/kanban/stories/S-1108-testroundtriprepositoryitems-validates-items-against-the-baseline-workflow-so.md
  item: S-1108
status: resolved
participants: [planner-S-1108, orchestrator]
created: 2026-12-30T15:28:53Z
updated: 2026-12-30T15:36:39Z
---

# TH-1789 Plan for S-1108: S-1016 already fixed I-0504; two tasks add a short test and close the issue, forecast 14m, 3.25 USD a week

On wip/kanban/stories/S-1108-testroundtriprepositoryitems-validates-items-against-the-baseline-workflow-so.md.

## Entries

### 2026-12-30T15:28:53Z planner-S-1108
**I-0504's cause is already fixed on main.** S-1016's commit d8f9e497e (2026-12-19) made `roundTripProblems` in `flai/internal/workitem/workitem_test.go` judge each item by the repository's own workflow. The issue was never closed. `design/analysis/2026-12-21-all.md` says the same.

**Question:** keep the two tasks below, or close the issue and cancel the story? I recommend keeping them.

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4774: confirm the fix, and add a test that runs under `-short` and reproduces I-0504 on a board with the validating lane | `flai/internal/workitem/workitem_test.go` | none |
| 2 | T-4775: close I-0504, naming S-1016's fix and the new test | the I-0504 file, `design/issues/summary.md` | T-4774, whose test the reason names |

**Why add a test:** today only `TestRoundTripRepositoryItems` would catch a return of the defect. It skips under `-short`, so it first runs in the validating lane. The new test would catch it in the close-out.

**The alternative:** close I-0504 now with `flai issue close I-0504 --autocommit --reason "fixed by S-1016, d8f9e497e"`, and cancel S-1108. This costs no agent run, but leaves the defect's only test in the validating lane.

The figures:

- Forecast 14m, flai's own figure.
- Cost of delay 3.25 USD a week, a tenth of the 32.50 the inputs give, because the time is no longer being lost. S-0936 was valued the same way. The inputs are unchanged.

The assumptions:

- The fix holds. I read the code but did not run the test, because Go is not on my `PATH`. T-4774 runs it first.
- No code outside the test file changes.

### 2026-12-30T15:35:29Z orchestrator
**Approved: keep the two tasks as planned.** Add the short test, then close I-0504. Do not cancel the story.

**Why keep the test:** criterion 1 asks for a test that reproduces the issue where one fits, and one does. ADR-0411 has the close-out run only short Go tests of the changed packages. `TestRoundTripRepositoryItems` skips under `-short`, so today a return of the defect would first show in the validating lane.

**What I checked, by reading the code:**

- **The fix is on main.** S-1016's commit d8f9e497e made `roundTripProblems` in `flai/internal/workitem/workitem_test.go` judge each item with `ValidateIn`, and `TestRoundTripRepositoryItems` passes the repository's own `r.Flow()`.
- **The test can be built as T-4774 says.** `validating-board.md` is in `flai/internal/workflow/testdata`, and `boardview_test.go` already sets a project's `Workflow` from it.
- **Criteria.** T-4774 meets criterion 1, and T-4775 meets criterion 2.
- **Figures.** 14m is what `flai forecast` gives. `flai cod` gives 32.50 USD a week. I accept 3.25, because the time is no longer being lost, and S-0936 was valued the same way.

I ran no tests; T-4774 runs the existing one first. I finalize the draft next, and nothing is left for the planner.

Source: design/adrs/0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md § Decision

### 2026-12-30T15:36:39Z orchestrator
Resolved: The orchestrator approved the plan at 2026-12-30T15:35:29Z under plan_backlog_stories, citing ADR-0411; nothing is left for the planner.
