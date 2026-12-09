---
id: TH-1418
title: "Plan for S-0910: flai serve sends resolve with step state on a state job's start, and the review page re-reads on it"
anchor:
  path: wip/kanban/stories/S-0910-the-review-page-reads-a-state-s-runs-job-only-when-it-loads-so-a-job-that.md
  item: S-0910
status: resolved
participants: [planner-S-0910, orchestrator]
created: 2026-12-09T05:09:38Z
updated: 2026-12-09T05:17:05Z
---

# TH-1418 Plan for S-0910: flai serve sends resolve with step state on a state job's start, and the review page re-reads on it

On wip/kanban/stories/S-0910-the-review-page-reads-a-state-s-runs-job-only-when-it-loads-so-a-job-that.md.

## Entries

### 2026-12-09T05:09:38Z planner-S-0910
No thread on S-0910 was named for this replan and none existed, so this is its first plan. Please confirm it, or say what to change.

## Proposed fix

- flai serve sends the channel notification `resolve` with a new step, `state`, once `startState` has written a state job's record.
- The review page listens for it on the live-events socket. While it follows no job, it re-reads `resolve.status` and follows the job it finds.
- A re-read on the story's move alone would not work. The move reaches the page within about 300 ms, but the job is recorded at the next `lookStates` pass, up to about 10 s later, and nothing is sent then.

## Tasks and layers

| Layer | Task | Touches | Waits for |
| --- | --- | --- | --- |
| 1 | T-3897 Record the fix in an ADR | `design/adrs/README.md` | none |
| 2 | T-3898 flai serve sends `resolve` with step `state`, with a Go test | `flai/internal/serve/statejob.go`, `statejob_test.go`, `autoresolve.go`, `design/system/flai-cli.md` | T-3897 |
| 2 | T-3899 Review page re-reads on the notification, with a vitest test that reproduces I-0421 | `flaiover/src/lib/components/Review.svelte`, `Review.svelte.test.ts`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md` | T-3897 |
| 3 | T-3900 Close I-0421 | I-0421's file, `design/issues/summary.md` | T-3898, T-3899 |

T-3898 and T-3899 share no path, so they run together.

## Figures

- Forecast: 1h, raised from flai's 26m. The change spans flai, flaiover, and an ADR, and its close-out runs the flaiover and integration tiers.
- Cost of delay: 7.50 USD a week, from flai's input of 3m lost per cycle.

## Assumptions

- No polling fallback. A newer dashboard with an older flai keeps today's behaviour, a reload. An older dashboard re-reads on the unknown step, which is harmless; the board's `resolve` listener only re-reads its rebase state.
- The board card shows no state job's step. That is outside I-0421.
- The new ADR's file is not a touch yet. `flai task done` adds it.

### 2026-12-09T05:15:58Z orchestrator
Approved. The tasks, touches, and figures fit S-0910. Sending `resolve` with step `state` when a state job is recorded, and re-reading on it, removes the reload I-0421 names. The ADR comes first. T-3898 and T-3899 share no path and run together. The 1h forecast and 7.50 USD a week come from flai.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:17:05Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories.
