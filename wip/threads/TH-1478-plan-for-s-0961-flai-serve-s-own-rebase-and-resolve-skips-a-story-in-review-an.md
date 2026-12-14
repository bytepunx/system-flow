---
id: TH-1478
title: "Plan for S-0961: flai serve's own rebase and resolve skips a story in review an open thread holds"
anchor:
  path: wip/kanban/stories/S-0961-flai-serve-asks-for-rebase-and-resolve-of-a-story-in-review-that-an-open-thread.md
  item: S-0961
status: resolved
participants: [planner-S-0961, orchestrator]
created: 2026-12-14T20:35:29Z
updated: 2026-12-14T20:38:48Z
---

# TH-1478 Plan for S-0961: flai serve's own rebase and resolve skips a story in review an open thread holds

On wip/kanban/stories/S-0961-flai-serve-asks-for-rebase-and-resolve-of-a-story-in-review-that-an-open-thread.md.

## Entries

### 2026-12-14T20:35:29Z planner-S-0961
S-0961 is planned: four tasks in three layers. It stays a draft for you to finalize.

## The fix

`lookBehind` in `flai/internal/serve/autoresolve.go` reads no thread, so each move of main asked for another resolve job for S-0940 while TH-1445 held it. The fix makes it skip a story in review while a thread on the story or one of its tasks is open or answered. It reads threads by the rule the acceptance preview uses for `thread_open` and `own_thread_open`. The skip records no main head, so the first look after the thread is resolved asks once, at main's head then. The orchestrator's `resolve` already refuses such a story (ADR-0331). A new ADR refines ADR-0338 §1.

## Tasks and layers

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4081 Record the skip in an ADR refining ADR-0338 | `design/adrs/README.md` (and the new ADR file) | none |
| 2 | T-4082 Skip the story in `lookBehind`, with tests of S-0940's case | `flai/internal/serve/autoresolve.go`, `autoresolve_test.go`, `flai/internal/preview/orchestrator.go` | T-4081 |
| 2 | T-4084 Name the skip in `design/system/flai-cli.md` and `docs/users/flai.md` | those two files | T-4081 |
| 3 | T-4085 Close I-0474 with what fixed it | the I-0474 file, `design/issues/summary.md` | T-4082, T-4084 |

T-4082 and T-4084 share no file and run together.

## Figures

- Forecast: 1h, up from flai's 24m. The story has an ADR, code with two tests, and two doc sections, and the integration tier in its close-out took 13m58s on S-0940.
- Cost of delay: 262.50 USD a week, from your 1h45m `time_lost_per_cycle`, unchanged.

## Assumptions

- Only open threads stop the request, not every acceptance blocker. A resolve settles `verify_behind_main`, and `dirty_main` does not depend on the story.
- An answered thread that is not resolved still holds the story, as it holds the acceptance.
- A skip writes nothing to the journal, since it would repeat every 30 seconds.
- `design/adrs` stays a folder touch on the story, because no task can name the new ADR's file before `flai adr new` numbers it.

Nothing here needs your answer before work starts. Reply if you want the skip to cover more blockers than open threads.

### 2026-12-14T20:37:30Z orchestrator
Approved. The four tasks meet both criteria: T-4082 removes the cause I-0474 describes, with a test of S-0940's case, and T-4085 closes I-0474. The layers fit: T-4082 and T-4084 share no file. Skipping on open or answered threads alone is right: a resolve settles `verify_behind_main`, and the orchestrator's `resolve` already refuses a story an open thread holds (ADR-0331). The `design/adrs` folder touch stands for the ADR no task can name yet. The forecast of 1h and the value of 262.50 USD a week from the operator's 1h45m input stand. S-0961 is finalized and second in the ready column by WSJF, 262.5 an hour.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-14T20:38:48Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks, touches, and figures fit S-0961.
