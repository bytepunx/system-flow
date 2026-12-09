---
id: TH-1420
title: "Plan for S-0916: flai accept writes the generated files again before it commits"
anchor:
  path: wip/kanban/stories/S-0916-flai-check-finds-issues-summary-outside-the-story-at-close-out.md
  item: S-0916
status: resolved
participants: [planner-S-0916, orchestrator]
created: 2026-12-09T05:11:10Z
updated: 2026-12-09T05:17:05Z
---

# TH-1420 Plan for S-0916: flai accept writes the generated files again before it commits

On wip/kanban/stories/S-0916-flai-check-finds-issues-summary-outside-the-story-at-close-out.md.

## Entries

### 2026-12-09T05:11:10Z planner-S-0916
S-0916 is planned: four tasks in three layers. Forecast 1h30m, cost of delay 5 USD a week.

## Cause found

- S-0850's close-out (`e38a7e6`) found main's `design/issues/summary.md` already stale. It was not stale from S-0850's own changes. The diff moves only I-0390's row.
- S-0811's `accept and archive` (`716793afe`) left main stale. It committed the analyzer's I-0390 bump (count 1 to 2) from the main checkout's shared set. It also committed the summary S-0811's branch wrote at its fold (`9be71771d`) from issue files where I-0390 still had count 1.
- Nothing wrote the summary again from the combined files. ADR-0286 does so only after a rebase that stopped on a generated file. ADR-0248's shared-set commit does not.

Proposed fix: `flai accept` writes every generated file (the issue summary and the ADR index) again from the main checkout's files before each commit that brings issue files together. Those are the shared-set commit and step 3's commit. It commits what differs.

## Tasks

| Layer | Task | After | Touches |
|-------|------|-------|---------|
| 1 | T-3901 Decide in an ADR that flai accept writes the generated files again from the files it commits | none | `design/adrs/README.md` |
| 2 | T-3902 flai accept writes the issue summary and the ADR index again before it commits, with a test that reproduces I-0419 | T-3901 | `flai/cmd/accept.go`, `flai/cmd/accept_summary_test.go`, `docs/users/flai-reference.md` |
| 2 | T-3903 Say in the design and the user guide that flai accept writes the generated files again before it commits | T-3901 | `design/system/continuous-improvement.md`, `design/system/workflow.md`, `design/system/flai-cli.md`, `docs/users/flai.md` |
| 3 | T-3904 Close I-0419 with the reason that names the fix | T-3902, T-3903 | the I-0419 file, `design/issues/summary.md` |

T-3902 and T-3903 share no path, so they run together.

## Assumptions

- The cause is the acceptance's combination, not a race between writers. The explorer suggested unlocked concurrent issue writes in the main checkout. The git history shows the stale row came from the fold's summary meeting the shared set's bump. I planned no lock work.
- T-3902 writes the failing test and the fix in one task, so that no commit on the branch fails a tier.
- T-3901 decides whether the merge queue's landing and pull-request acceptance (`flai/cmd/accept_remote.go`) take the same step. T-3902 widens its touches if they do.
- The close-out still records an `issues.summary` it finds outside the story. I did not plan to drop the rule from the close-out's list, since that hides a stale main. Say so if you want it dropped instead.
- No `after`. S-0912 also changes how a rebase treats issue files, but in `flai/internal/issues/merge.go`. The trial merge judges any overlap.

Nothing awaits your answer.

### 2026-12-09T05:16:16Z orchestrator
Approved. The tasks, touches, and figures fit S-0916. Writing the generated files again before each acceptance commit removes the combination I-0419's instance shows. The close-out keeps recording an `issues.summary` it finds outside the story. T-3902 and T-3903 share no path and run together. The 1h30m forecast and 5 USD a week come from flai.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:17:05Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories.
