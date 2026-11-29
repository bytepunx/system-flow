---
id: S-0862
type: story
nature: remediation
title: A flai serve restart cancels a story's kluster deploy or checks, and the cancelled run is taken as a failure that sends the story back from review
status: done
owner: alex
created: 2026-11-29T08:09:17Z
updated: 2026-11-29T10:34:39Z
transitions:
  - to: ready
    at: 2026-11-29T08:55:13Z
    by: orchestrator
  - to: in-progress
    at: 2026-11-29T08:58:14Z
    by: agent-S-0862
  - to: review
    at: 2026-11-29T10:33:14Z
    by: agent-S-0862
  - to: done
    at: 2026-11-29T10:34:39Z
    by: orchestrator
tags: []
topics: [serve, kluster, release]
touches: [design/system/kluster.md, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/checks.go, flai/internal/serve/checks_test.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/kluster/deploy.go, flai/internal/kluster/deploy_test.go, flai/internal/kluster/request.go, flai/internal/kluster/request_test.go, flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, flai/internal/serve/serve.go, flai/internal/mcpserver/kluster.go, flai/internal/mcpserver/kluster_test.go, flai/cmd/kluster.go, flai/cmd/kluster_test.go, flai/cmd/checks_test.go, docs/operators/index.md, docs/users/flai.md, design/issues/I-0431-a-flai-serve-restart-cancels-a-story-s-kluster-deploy-or-checks-and-the.md, design/issues/summary.md, design/adrs/0335-a-kluster-job-that-flai-serve-s-own-stop-cuts-ends-interrupted-not-failed-sends.md, design/adrs/README.md, flai/internal/hostapi/kluster.go, flai/internal/hostapi/kluster_test.go, flai/internal/inbox/events.go, flai/internal/inbox/events_test.go, design/system/flai-cli.md, design/issues/I-0434-flai-guard-refuses-a-story-s-agent-a-bash-line-that-names-a-path-under-flai.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 5718
  priced_by: harness
  turns:
    - day: 2026-11-29
      ceremony: 3
      work: 51
  models:
    - model: claude-opus-5-5
      input: 504
      output: 220930
      cache_read: 38913352
      cache_write: 2334481
      cost: 24.8143
  strategic:
    - kind: planner
      seconds: 108
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 29
          output: 8450
          cache_read: 2068871
          cache_write: 65302
          cost: 1.1053
    - kind: orchestrator
      seconds: 107
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 40
          output: 343
          cache_read: 1495768
          cache_write: 233721
          cost: 0.5608
        - model: claude-sonnet-5-5
          input: 6
          output: 53
          cache_read: 45296
          cache_write: 34893
          cost: 0.0663
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h
    by: flai
    at: 2026-11-29T08:09:17Z
  value: 150
  by: planner-S-0862
  at: 2026-11-29T08:54:27Z
forecast:
  duration: 2h
  delivery: 2026-11-29T11:25:00Z
  basis: "Its own forecast of 2h; 1st in the pull order with an in-progress limit of 3, behind S-0860 and S-0863."
  by: flai
  at: 2026-11-29T08:58:06Z
finalized:
  by: orchestrator
  at: 2026-11-29T08:55:09Z
---
# S-0862 A flai serve restart cancels a story's kluster deploy or checks, and the cancelled run is taken as a failure that sends the story back from review

## Goal

This story remediates [I-0431](../../../design/issues/I-0431-a-flai-serve-restart-cancels-a-story-s-kluster-deploy-or-checks-and-the.md), "A flai serve restart cancels a story's kluster deploy or checks, and the cancelled run is taken as a failure that sends the story back from review". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0431 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0431 is closed with `flai issue close I-0431 --reason` saying what fixed it

## Tasks
- T-3681 Decide in an ADR that a kluster job serve's own stop cancels is interrupted, not failed, is run or asked again after the restart, and that the auto-upgrade drains the kluster pass
- T-3682 Record a review deploy, checks run, teardown, or promotion that serve's stop cancels as interrupted, send nothing back, and run it again at the next serve's look
- T-3683 Ask again once, at serve's start, an asked kluster deploy or checks run a restart left interrupted
- T-3684 Hold the auto-upgrade while a kluster job runs, start no kluster job meanwhile, and hold and put back an asked kluster request as a close-out's is
- T-3685 Document what a flai serve restart does to a story's kluster jobs for operators and users, and close I-0431

## Notes

Cost of delay inputs set by flai from I-0431. time_lost_per_cycle 1h carried over from I-0431's Impact section. Its Impact time_lost_per_cycle was taken rather than the 12m derived from its cost and count.

### Planning

The cause, from the code. `runChecks` in `flai/internal/serve/kluster.go` sends the story back on any checks run that did not pass, and a serve stop cancels the run's context, so `checks.go` ends it `cancelled` and `runChecks` warns `kluster checks failed` and sends the story back. The deploy, teardown, and promote paths test `ctx.Err()` and return, but the deploy's record reads failed, and a review checks run cut by a stop is never run again: the deploy wrote the head's tried entry, so `lookReview` skips it. The ADR-0320 drain in `upgrade.go` counts only the verify pass's jobs: `serve.go` builds `newKlusterPass` with no drain, so the auto-upgrade never waits for a kluster job. An asked job (`kluster_deploy`, `flai checks run --job`) that a restart cut is ended `interrupted` by `sweepAsked` in `kluster_requests.go` and asked for by nobody again.

The fix proposed, decided in T-3681's ADR before any code, follows ADR-0320 and the issue's recommendation. A kluster deploy, checks run, teardown, or promotion that serve's own stop cancels, told apart from a timeout and an operator's `flai checks cancel` by the context's cause, is recorded `interrupted`, opens no thread, sends nothing back, and is queued again by the next serve's look. An asked job a restart cut is asked again once, as ADR-0320 §5 does for a close-out. The auto-upgrade drains the kluster pass's running jobs as it drains the verify pass's, within the same 45-minute bound, and the pass starts no new job while the drain holds.

Layers: T-3681 first; T-3682 and T-3683 together, since they share no file; T-3684 after both, since it changes `kluster.go`, `kluster_requests.go`, and `request.go` after them; T-3685 last.

Touches, all files; no folder touch:

| Touch | Source |
|-------|--------|
| `flai/internal/serve/kluster.go`, `kluster_test.go` | layout: the kluster pass, `runChecks`, `deploy`, `sendBack`, `lookReview`, `promote` |
| `flai/internal/serve/checks.go`, `checks_test.go` | layout: `RunChecksAs` and `runOneCheck`, where a cancel becomes `cancelled` |
| `flai/internal/kluster/deploy.go`, `deploy_test.go` | layout: the deploy's record and the context error it writes |
| `flai/internal/serve/kluster_requests.go`, `kluster_requests_test.go` | layout: `sweepAsked`, where an asked job ends `interrupted` |
| `flai/internal/kluster/request.go`, `request_test.go` | layout: `Request` and `Answer`, which gain the asked-again and held marks |
| `flai/internal/serve/upgrade.go`, `upgrade_test.go`, `serve.go` | layout: the drain and where the kluster pass is built |
| `flai/internal/mcpserver/kluster.go`, `kluster_test.go`, `flai/cmd/kluster.go`, `kluster_test.go`, `flai/cmd/checks.go`, `checks_test.go` | layout and S-0846: a held answer is printed as an answer, as `verify` prints one |
| `design/system/kluster.md` | design: § Waiting and failures, § A failed deploy holds the story |
| `docs/operators/index.md`, `docs/users/flai.md` | design: the auto-upgrade's drain and "When a story's deploy or its checks fail" |
| `design/issues/I-0431-…md`, `design/issues/summary.md` | criterion 2, `flai issue close` |

The new ADR's file is not named: its number is not known until `flai adr new`, and `flai task done` widens T-3681's touches with it. `flai touches suggest` listed nothing before the story had touches; these come from an explorer's reading of the code and from S-0846, which changed the same drain. Run again on them, it lists co-change paths none of which this change needs: `design/system/flai-cli.md` (25%) holds the close-out job, not the kluster pass, whose design is `kluster.md`; `docs/users/flai-reference.md` changes only with a flag, and none is added; `design/adrs/README.md` is generated.

No `after`: the story reads no output of another open story.

Forecast: 2h. `flai forecast` gave 5m from a size of 2 with no touches, then 53m from a size of 26 once the touches were written. Raised to 2h: S-0846, the same drain for close-outs, in four tasks, was forecast 1h30m and took about 1h51m from start to review; this story has five tasks and three paths of its own (interrupted, asked again, drained). Delivery is flai's start, about 10:08, plus 2h.

Cost of delay: 150 USD a week, as `flai cod` works it from the input flai carried over from I-0431 (1h lost per 168h cycle at 150 USD an hour). It stands: the issue counts seven occurrences in eleven days, each sending a healthy story back or repeating a deploy.

Assumed: an operator's `flai checks cancel` of a review run keeps today's behaviour; only a cancel by serve's own stop is an interruption. The thread on this story raises it.

### Accepted by the orchestrator

- Verified: 8988bdf586313c92002a4f3a8b1c1f0ff1974ab3
- At: 2026-11-29T10:34:39Z

Verdict: pass
- 1: flai/internal/serve/kluster.go, flai/internal/serve/checks.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/upgrade.go, flai/internal/serve/serve.go, flai/internal/kluster/deploy.go, flai/internal/kluster/request.go, flai/internal/serve/kluster_test.go, flai/internal/serve/checks_test.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/upgrade_test.go, flai/internal/kluster/deploy_test.go, design/adrs/0335-a-kluster-job-that-flai-serve-s-own-stop-cuts-ends-interrupted-not-failed-sends.md
- 2: design/issues/I-0431-a-flai-serve-restart-cancels-a-story-s-kluster-deploy-or-checks-and-the.md, design/issues/summary.md
