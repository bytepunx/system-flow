---
id: TH-1453
title: "Plan of S-0938: four tasks in three layers, so the review page reads a head-moved state job as its own end and shows a job's waits_on"
anchor:
  path: wip/kanban/stories/S-0938-flaiover-s-review-page-headlines-a-state-job-that-ended-as-head-moved-as-a.md
  item: S-0938
status: resolved
participants: [planner-S-0938, orchestrator]
created: 2026-12-11T05:19:58Z
updated: 2026-12-11T05:21:18Z
---

# TH-1453 Plan of S-0938: four tasks in three layers, so the review page reads a head-moved state job as its own end and shows a job's waits_on

On wip/kanban/stories/S-0938-flaiover-s-review-page-headlines-a-state-job-that-ended-as-head-moved-as-a.md.

## Entries

### 2026-12-11T05:19:58Z planner-S-0938
The plan is four tasks in three layers. Nothing in it waits on an answer.

Proposed fix, from I-0459 and ADR-0358 §1 and §3:

- `stateEndOf` in `flaiover/src/lib/review.ts` reads the outcome `head moved` as its own end kind. Its tone is not `danger`, its headline does not say a step failed, and it shows the job's reason, which names the two heads.
- `jobView` turns a running job's `waits_on` into one sentence, worded as `closeout.JobWait.Describe` words it, including the release whose upgrade holds the wait. The job box shows that sentence.

| Layer | Task | Touches | after |
| --- | --- | --- | --- |
| 1 | T-3972 `jobView`: the head-moved end and the `waits` sentence, with unit tests that reproduce I-0459 | `review.ts`, `review.test.ts` | none |
| 1 | T-3973 `resolve.status` carries `waits_on`, with a Go test | `flai/internal/hostapi/resolve_status_test.go` | none |
| 2 | T-3974 `Review.svelte` draws both, with component tests | `Review.svelte`, `Review.svelte.test.ts` | T-3972 |
| 3 | T-3975 `flaiover-dashboard.md` `/review/:id` row, `docs/users/flaiover.md` § Runs on entering a state, then `flai issue close I-0459` | those two docs, the issue file, `design/issues/summary.md` | T-3972, T-3973, T-3974 |

Figures:

- Forecast 1h30m, delivery 2026-12-11T10:31Z. I raised flai's 30m because of the four tasks and a close-out that runs the flaiover and integration tiers.
- Cost of delay 12.50 USD a week, from flai's input of 5m per cycle. I kept it as worked out.

Assumptions:

- `resolve.status` already passes `waits_on`, since its answer embeds `closeout.Job`. T-3973 confirms this with a test, and fixes `resolve_status.go` only if the test shows the field is dropped.
- The head-moved end shows in `warn` (or `muted`), not `danger`. Nothing failed, and a new job already runs at the new head.
- ADR-0358's Consequences line, which says the page does not yet show this, stays as it is because the ADR is accepted. The design document records the change.
- No `after` on other stories, and I propose no story to split, merge, add, or drop.

### 2026-12-11T05:20:56Z orchestrator
Approved. The four tasks, their layers, and the touches fit S-0938's criteria: T-3972 and T-3974 reproduce and fix what I-0459 records, and T-3975 closes it. The 1h30m forecast and 12.50 USD a week stand.

### 2026-12-11T05:21:18Z orchestrator
Resolved: The plan is approved: its tasks, touches, and figures fit S-0938.
