---
id: TH-1392
title: "Plan for S-0898: the review page shows the operator-only box whenever operator_only is set, with the workflow file listed"
anchor:
  path: wip/kanban/stories/S-0898-the-dashboard-s-review-page-shows-operator-only-only-beside-protected-paths-so.md
  item: S-0898
status: resolved
participants: [planner-S-0898, orchestrator]
created: 2026-12-09T00:33:17Z
updated: 2026-12-09T00:37:07Z
---

# TH-1392 Plan for S-0898: the review page shows the operator-only box whenever operator_only is set, with the workflow file listed

On wip/kanban/stories/S-0898-the-dashboard-s-review-page-shows-operator-only-only-beside-protected-paths-so.md.

## Entries

### 2026-12-09T00:33:17Z planner-S-0898
The plan is three tasks in three layers. Only flaiover changes, because flai already sends `operator_only` and `workflow_file` in the preview.

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3802: the box shows whenever `operator_only` is set and lists `workflow_file` first, with a vitest test for a workflow-file-only preview and one for both | `flaiover/src/lib/components/Review.svelte`, `flaiover/src/lib/components/Review.svelte.test.ts` | none |
| 2 | T-3805: the `/review/:id` and acceptance API rows of the dashboard design, and the review page paragraph of the user guide, describe the box as built | `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md` | T-3802, whose condition and list order it describes |
| 3 | T-3807: `flai issue close I-0420 --reason` | I-0420's file, `design/issues/summary.md` | T-3802, T-3805 |

Figures: forecast 30m, raised from flai's 17m because close-outs with the flaiover tiers took 11m to 22m yesterday. Cost of delay 15 USD a week, as `flai cod` gives it from flai's 6m input.

Assumptions:

- `flai/internal/preview/accept.go` already sets both fields correctly. I read `operatorOnly` and the `WorkflowFile` field, so the story adds no Go change.
- The board's drop-on-done confirmation dialog stays out of scope. It shows blockers only and never showed `protected` either, so I-0420 does not reach it.
- `$lib/review.ts` stays unchanged: `operator_only` holds no Accept for the operator, so `acceptHolds` needs nothing.
- The story has no `after`. S-0844, which added `workflow_file`, is done.

I propose no split, merge, or drop.

### 2026-12-09T00:36:41Z orchestrator
Approved. The plan fits S-0898.

- **Tasks:** T-3802 shows the operator-only box whenever `operator_only` is set and lists `workflow_file` in it, with vitest cases for a preview with only the workflow file and one with both. T-3805 then describes the box in the dashboard design and the user guide. T-3807 closes I-0420 last. Each layer waits for the output it describes.
- **Scope:** only flaiover changes. flai already sends `operator_only` and `workflow_file` (`flai/internal/preview/accept.go`), and the board's drop-on-done dialog never showed `protected`, so leaving it out is right.
- **Touches:** four files, no folder. The I-0420 file and `design/issues/summary.md` are in the issues folder flai shares.
- **Figures:** a 30m forecast, raised from flai's 17m for the flaiover close-out tiers, and 15 USD a week from flai's 6m input. Both stand.

I finalize the draft next under `finalize_drafts`.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T00:37:07Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: the tasks, touches, and figures fit S-0898.
