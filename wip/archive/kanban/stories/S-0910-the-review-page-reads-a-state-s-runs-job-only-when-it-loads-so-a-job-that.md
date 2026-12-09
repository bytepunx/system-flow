---
id: S-0910
type: story
nature: improvement
title: The review page reads a state's runs job only when it loads, so a job that starts while the page is open shows only after a reload
status: done
owner: alex
created: 2026-12-09T00:06:19Z
updated: 2026-12-09T17:48:29Z
transitions:
  - to: ready
    at: 2026-12-09T05:12:11Z
    by: alex
  - to: in-progress
    at: 2026-12-09T17:02:58Z
    by: agent-S-0910
  - to: review
    at: 2026-12-09T17:47:14Z
    by: agent-S-0910
  - to: done
    at: 2026-12-09T17:48:29Z
    by: orchestrator
tags: [flai, flaiover, dashboard]
topics: [dashboard]
touches: [design/adrs/README.md, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/autoresolve.go, design/system/flai-cli.md, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0421-the-review-page-reads-a-state-s-runs-job-only-when-it-loads-so-a-job-that.md, design/issues/summary.md, design/adrs/0355-flai-serve-tells-the-dashboard-when-a-state-s-runs-job-starts-and-the-review.md, flaiover/src/lib/events.ts, flaiover/src/lib/server/agent.ts]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2665
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 1
      work: 138
  models:
    - model: claude-opus-5-5
      input: 362
      output: 47524
      cache_read: 42207751
      cache_write: 546795
      cost: 13.077
  strategic:
    - kind: planner
      seconds: 15
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 12
          output: 1472
          cache_read: 938908
          cache_write: 15080
          cost: 0.323
    - kind: orchestrator
      seconds: 89
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 25
          output: 262
          cache_read: 1044625
          cache_write: 156502
          cost: 0.4065
        - model: claude-sonnet-5-5
          input: 4
          output: 40
          cache_read: 14405
          cache_write: 31220
          cost: 0.0385
cost_of_delay:
  inputs:
    time_lost_per_cycle: 3m
    by: flai
    at: 2026-12-09T00:06:19Z
  value: 7.5
  by: planner-S-0910
  at: 2026-12-09T05:09:26Z
forecast:
  duration: 1h
  delivery: 2026-12-09T18:01:00Z
  basis: "Its own forecast of 1h; 1st in the pull order with an in-progress limit of 3, behind S-0901, S-0912 and S-0914."
  by: flai
  at: 2026-12-09T16:34:44Z
finalized:
  by: alex
  at: 2026-12-09T05:11:57Z
---
# S-0910 The review page reads a state's runs job only when it loads, so a job that starts while the page is open shows only after a reload

## Goal

This story remediates [I-0421](../../../design/issues/I-0421-the-review-page-reads-a-state-s-runs-job-only-when-it-loads-so-a-job-that.md), "The review page reads a state's runs job only when it loads, so a job that starts while the page is open shows only after a reload". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0421 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0421 is closed with `flai issue close I-0421 --reason` saying what fixed it

## Tasks
- T-3897 Record in an ADR that flai serve tells the dashboard when a state's runs job starts and the review page re-reads its job then
- T-3898 flai serve sends the resolve notification with step state once a state's runs job is recorded, with a test
- T-3899 The review page re-reads resolve.status on a resolve notification for its story while it follows no job, with a test
- T-3900 Close I-0421 with the reason naming the notification and the review page's re-read

## Notes

Cost of delay inputs set by flai from I-0421. time_lost_per_cycle 3m: 5m per occurrence × 1 occurrence ÷ 1.6 cycles of 168h (first reported 2026-11-28T01:47:30Z, 10.9 days before this story).

### Planning

Proposed fix, which T-3897 records in an ADR before the code: flai serve sends the channel notification `resolve` with a new step, `state`, once `startState` has written a state job's record, and the review page listens for it on the live-events socket and re-reads `resolve.status` while it follows no job. A re-read on the story's move alone would not do: the move reaches the page within about 300 ms, but the state job is recorded at the next `lookStates` pass, up to about 10 s later, and nothing is sent when it is.

Touches, all files, none declared before this plan:

| Path | Source | Why |
| --- | --- | --- |
| `design/adrs/README.md` | layout | the ADR index the new ADR joins (T-3897) |
| `flai/internal/serve/statejob.go` | layout | `startState` records the job and sends nothing (T-3898) |
| `flai/internal/serve/statejob_test.go` | layout | the new notification test (T-3898) |
| `flai/internal/serve/autoresolve.go` | layout | `tellResolve`, which sends `resolve` (T-3898) |
| `design/system/flai-cli.md` | design | the paragraph that lists the notification's steps (T-3898) |
| `flaiover/src/lib/components/Review.svelte` | layout | the page's `load()` and `followResolve` (T-3899) |
| `flaiover/src/lib/components/Review.svelte.test.ts` | layout | the S-0814 state-job tests the new test joins (T-3899) |
| `design/system/flaiover-dashboard.md` | design | the `/review/:id` row that names I-0421 (T-3899) |
| `docs/users/flaiover.md` | design | "reload the page to see a job" under Runs on entering a state (T-3899) |
| I-0421's file and `design/issues/summary.md` | layout | `flai issue close` (T-3900) |

`flai touches suggest` lists only hub documents that co-change with these (`docs/users/flai.md` 43%, `docs/operators/index.md` 17%), none of which describes the page or the notification, so none is added. The new ADR's own file cannot be named yet; no folder touch is kept for it, since the ADR index is in flai's built-in shared set and `flai task done` widens the touches with the file.

Forecast: `flai forecast` gave 26m (126 s per unit over 46 medium improvement stories on claude-opus-5-5, size 12). Raised to 1h: the change spans flai and flaiover and an ADR, and its close-out runs the flaiover and integration tiers, which took 14m and 31m on S-0897 and S-0900 today. Delivery moved by the same 34 minutes from flai's 09:29Z.

Cost of delay: 7.50 USD a week, as `flai cod` works it from the input flai set from I-0421 (3m lost per 168h cycle at 150 USD an hour). Kept: the issue has one instance, and no other input is given.

No `after`: the story reads nothing another open story writes.

### Accepted by the orchestrator

- Verified: 961f4bc4d8d434363d0b8c738dfd68ec32853b89
- At: 2026-12-09T17:48:29Z

Verdict: pass, verified at 961f4bc4d8d434363d0b8c738dfd68ec32853b89; close-out passed every step at that commit
- 1: flai/internal/serve/statejob.go, flai/internal/serve/autoresolve.go, flai/internal/serve/statejob_test.go, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/events.ts, flaiover/src/lib/server/agent.ts, design/adrs/0355-flai-serve-tells-the-dashboard-when-a-state-s-runs-job-starts-and-the-review.md
- 2: design/issues/I-0421-the-review-page-reads-a-state-s-runs-job-only-when-it-loads-so-a-job-that.md, design/issues/summary.md
