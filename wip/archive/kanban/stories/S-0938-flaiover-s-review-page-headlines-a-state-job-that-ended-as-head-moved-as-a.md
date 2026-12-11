---
id: S-0938
type: story
nature: remediation
title: flaiover's review page headlines a state job that ended as head moved as a failed step, and shows no job's waits_on
status: done
owner: alex
created: 2026-12-11T04:44:29Z
updated: 2026-12-11T07:36:59Z
transitions:
  - to: ready
    at: 2026-12-11T05:21:18Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-11T06:59:20Z
    by: agent-S-0938
  - to: review
    at: 2026-12-11T07:35:19Z
    by: agent-S-0938
  - to: done
    at: 2026-12-11T07:36:59Z
    by: orchestrator
tags: [dashboard]
topics: [dashboard, kluster]
touches: [flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flai/internal/hostapi/resolve_status_test.go, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0459-flaiover-s-review-page-headlines-a-state-job-that-ended-as-head-moved-as-a.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2179
  priced_by: harness
  turns:
    - day: 2026-12-11
      test_runs: 1
      work: 25
  models:
    - model: claude-opus-5-5
      input: 58
      output: 20403
      cache_read: 7556037
      cache_write: 332075
      cost: 4.5761
  strategic:
    - kind: planner
      seconds: 81
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 19
          output: 6009
          cache_read: 1514474
          cache_write: 65928
          cost: 0.9506
    - kind: orchestrator
      seconds: 195
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 31
          output: 307
          cache_read: 1228005
          cache_write: 164994
          cost: 0.4816
        - model: claude-sonnet-5-5
          input: 12
          output: 101
          cache_read: 151863
          cache_write: 38505
          cost: 0.1605
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: flai
    at: 2026-12-11T04:44:29Z
  value: 12.5
  by: planner-S-0938
  at: 2026-12-11T05:19:48Z
forecast:
  duration: 1h30m
  delivery: 2026-12-11T08:44:00Z
  basis: "Its own forecast of 1h30m; 1st in the pull order with an in-progress limit of 2, behind S-0933."
  by: flai
  at: 2026-12-11T06:59:00Z
finalized:
  by: alex
  at: 2026-12-11T04:47:10Z
---
# S-0938 flaiover's review page headlines a state job that ended as head moved as a failed step, and shows no job's waits_on

## Goal

This story remediates [I-0459](../../../design/issues/I-0459-flaiover-s-review-page-headlines-a-state-job-that-ended-as-head-moved-as-a.md), "flaiover's review page headlines a state job that ended as head moved as a failed step, and shows no job's waits_on". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0459 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0459 is closed with `flai issue close I-0459 --reason` saying what fixed it

## Tasks
- T-3972 jobView reads a state job that ended as head moved as its own end, and names what a running job waits on, with tests
- T-3973 resolve.status's answer carries a running state job's waits_on, with a test
- T-3974 The review page's job box shows a head-moved end in warn and a running job's wait, with tests
- T-3975 The dashboard design and the flaiover guide say how the review page shows a head-moved job and a job's wait, and I-0459 is closed

## Notes

Cost of delay inputs set by flai from I-0459. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-09T20:07:35Z, 1.4 days before this story; under one cycle counts as one).

### Planning

Proposed fix, from I-0459's one instance and ADR-0358 §1 and §3:

- `stateEndOf` in `flaiover/src/lib/review.ts` reads the outcome `head moved` (`closeout.OutcomeMoved`) as its own end. That end is not in `danger` and does not say a step failed. It shows the job's reason, which names the two heads.
- `jobView` turns a running job's `waits_on` (`closeout.JobWait`) into one sentence, worded as `JobWait.Describe` words it. The review page's job box shows that sentence.
- `resolve.status` already embeds `closeout.Job`, so `waits_on` should reach the page as it is. A Go test makes sure of it.

ADR-0358's Consequences say the review page does not yet show this. The ADR is accepted and stays as it is; the design document records the change.

Plan, in layers:

| Layer | Task | What it does |
| --- | --- | --- |
| 1 | T-3972 | `jobView`: the head-moved end and the `waits` sentence, with unit tests |
| 1 | T-3973 | `resolve.status` carries `waits_on`, with a Go test |
| 2 | T-3974 | `Review.svelte` draws both, with component tests (reads T-3972's fields) |
| 3 | T-3975 | design and user docs, then `flai issue close I-0459` |

Touches, all files:

| Paths | Source | Why |
| --- | --- | --- |
| `flaiover/src/lib/review.ts`, `review.test.ts` | design | `stateEndOf` and `jobView`, which I-0459 names |
| `flaiover/src/lib/components/Review.svelte`, `Review.svelte.test.ts` | layout | the job box that draws `jobView` (`resolve-job`, `END_TONE`) |
| `flai/internal/hostapi/resolve_status_test.go` | layout | the host method the page reads the job through |
| `design/system/flaiover-dashboard.md` | design | the `/review/:id` row describes the state job's ends |
| `docs/users/flaiover.md` | design | § Runs on entering a state lists how a job ends |
| `design/issues/I-0459-…md`, `design/issues/summary.md` | declared by the criteria | `flai issue close` writes both |

`flai touches suggest` lists only hub files that co-change with these paths, such as `design/system/flai-cli.md` and `docs/users/flai.md` at 10%. No command, setting, or flai behaviour changes, so none of them is added. Review.svelte has no examples file under `design/components/`.

Forecast: `flai forecast` gave 30m. I raised it to 1h30m for the reasons in the forecast's basis.

Cost of delay: 12.50 USD a week, as `flai cod` works it out from the input flai set from I-0459: 5m lost per 168h cycle at 150 USD an hour. I kept it, since nothing here gives a reason to change it.

No `after`: the story reads nothing that another open story writes.

### Accepted by the orchestrator

- Verified: 55d3dddb7c9b2a7cd7f4cc79bbfa60d4bd7349c1
- At: 2026-12-11T07:36:59Z

Verdict: accept. Both criteria are met at 55d3dddb7c9b2a7cd7f4cc79bbfa60d4bd7349c1, the close-out passed there, and the verifier found no defect that withholds acceptance.

- 1: flaiover/src/lib/review.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/Review.svelte.test.ts, flai/internal/hostapi/resolve_status_test.go, design/system/flaiover-dashboard.md, docs/users/flaiover.md
- 2: design/issues/I-0459-flaiover-s-review-page-headlines-a-state-job-that-ended-as-head-moved-as-a.md, design/issues/summary.md
