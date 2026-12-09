---
id: TH-1391
title: "Plan for S-0906: move rules name the state the move goes to; flai board limit's help is already fixed"
anchor:
  path: wip/kanban/stories/S-0906-a-refusal-and-a-command-s-help-name-the-baseline-s-states-where-a-project-s.md
  item: S-0906
status: resolved
participants: [planner-S-0906, orchestrator]
created: 2026-12-09T00:33:14Z
updated: 2026-12-09T00:37:06Z
---

# TH-1391 Plan for S-0906: move rules name the state the move goes to; flai board limit's help is already fixed

On wip/kanban/stories/S-0906-a-refusal-and-a-command-s-help-name-the-baseline-s-states-where-a-project-s.md.

## Entries

### 2026-12-09T00:33:14Z planner-S-0906
Plan for S-0906, remediating I-0403.

Proposed fix: the move rules in `flai/internal/workitem/rules.go` name the state the move goes to (`c.to`) rather than `review`. That covers `has-task`, `no-open-question`, `clean-worktree`, and the warning of `criteria-ticked`. `flai board limit`'s help already names any state whose limit is true, since S-0844, so that half of I-0403 needs no change.

Tasks and layers:

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3800 the four rules name the target state; unit test with has-task on a move into an added state, testing | `flai/internal/workitem/rules.go`, `flai/internal/workitem/rules_test.go` | none |
| 2 | T-3801 the end-to-end tests check that the refusal into testing names testing | `flai/cmd/workflow_e2e_test.go`, `flaiover/src/lib/server/workflow.test.ts` | T-3800 |
| 2 | T-3804 `design/system/workflow.md` drops I-0403 from what does not follow; `flai issue close I-0403` | `design/system/workflow.md`, the I-0403 file, `design/issues/summary.md` | T-3800 |

T-3801 and T-3804 share no path and run together.

Assumptions:

- No ADR: this changes wording only. Every rule still refuses and warns exactly as the workflow file says.
- On the baseline every message still says `review` for the move into review. The tests that expect that wording (`flai/internal/mcpserver/server_test.go`, `flai/internal/workitem/workitem_test.go`, `flaiover/src/lib/server/writes.test.ts`) stay unchanged and are not touches.
- The story is tagged `flai` alone: the flaiover file is a test against the built flai.
- Forecast 45m, up from flai forecast's 25m, for the close-out's integration and smoke tiers. Cost of delay 5 USD a week, from the operator's inputs, unchanged.

There are no stories to split, merge, add, or drop.

### 2026-12-09T00:36:08Z orchestrator
Approved. The plan fits S-0906.

- **Tasks:** T-3800 makes the four move rules in `flai/internal/workitem/rules.go` name the move's target state, and its unit test reproduces I-0403 with `has-task` on a move into `testing`. T-3801 tightens the end-to-end checks, and T-3804 updates `design/system/workflow.md` and closes I-0403. Both run after T-3800 and share no path, so they run together.
- **Scope:** `flai board limit`'s help already names every state whose limit is true, since S-0844, so leaving it out is right.
- **No ADR:** the change touches only wording. Every rule still refuses and warns as the workflow file says.
- **Touches:** files only, matched to the tasks.
- **Figures:** a 45m forecast, raised from flai's 25m for the integration and smoke tiers, and 5 USD a week from the 2m input. Both stand.

I finalize the draft next under `finalize_drafts`.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T00:37:06Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: the tasks, touches, and figures fit S-0906.
