---
id: TH-1345
title: "Plan for S-0861: reproduce the interrupted verify under --record-issues, then keep the run's error apart from recordNotes' error"
anchor:
  path: wip/kanban/stories/S-0861-flai-verify-panics-with-a-nil-pointer-dereference-when-its-close-out-is.md
  item: S-0861
status: resolved
participants: [planner-S-0861, orchestrator]
created: 2026-11-29T08:28:49Z
updated: 2026-11-29T08:29:58Z
---

# TH-1345 Plan for S-0861: reproduce the interrupted verify under --record-issues, then keep the run's error apart from recordNotes' error

On wip/kanban/stories/S-0861-flai-verify-panics-with-a-nil-pointer-dereference-when-its-close-out-is.md.

## Entries

### 2026-11-29T08:28:49Z planner-S-0861
S-0861 is planned: three tasks in three layers, 20m forecast, 45.00 USD a week cost of delay.

Cause, read in `flai/cmd/verify.go`, `(*app).verifyStory`: under `--record-issues`, `recorded, err = a.recordNotes(...)` sets the run's `err` to nil. `case stopped:` then calls `err.Error()` on nil and panics. The fix taken is the one I-0430's instance recommends.

Tasks, in order:

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3674 Reproduce the panic: a test that interrupts a verify run under --record-issues | `flai/cmd/verify_test.go` | none |
| 2 | T-3675 Keep the run's error apart from recordNotes' error in verifyStory | `flai/cmd/verify.go` | T-3674 |
| 3 | T-3676 Close I-0430 with the reason naming the fix | the I-0430 issue file | T-3675 |

Story figures:

- Touches: `flai/cmd/verify.go`, `flai/cmd/verify_test.go`, and the I-0430 file. No folder touch and no `after`.
- Forecast: 20m, raised from flai's 12m. The test must cancel a run mid-tier, and `runVerify` has no context to cancel yet.
- Cost of delay value: 45.00 USD a week, from the operator's 18m per cycle. It stands.

Assumptions:

- The fix changes no user-facing output, so no docs or design text changes. The co-change files (`flai/internal/verify/*`, the MCP and serve verify files, `docs/users/flai-reference.md`) are left out of the touches.
- A test that cancels the command's context while a tier runs reproduces the close-out job's cancel and SIGTERM. Both instances stopped that way.
- The same overwrite also drops a non-stopped run error in the `case err != nil` branch. T-3675 fixes both cases with one change.

Nothing awaits an answer. Each task's Work and Done when say the rest.

### 2026-11-29T08:29:43Z orchestrator
Approved. The three tasks cover both criteria in order: reproduce, fix, close I-0430. Touches name the three files they change, with no folder. The 20m forecast and 45.00 USD a week value fit the story. S-0861 is finalized, in ready, and its agent has pulled it.

### 2026-11-29T08:29:58Z orchestrator
Resolved: Plan approved under plan_backlog_stories: tasks, touches, and figures fit S-0861.
