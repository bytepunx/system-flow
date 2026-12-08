---
id: S-0882
type: story
nature: remediation
title: The deployments page's Run checks drops kluster.checks's answer, so a click answered with a running job or queuing nothing looks like it did nothing
status: done
owner: alex
created: 2026-12-07T23:36:35Z
updated: 2026-12-08T00:28:22Z
transitions:
  - to: ready
    at: 2026-12-07T23:40:39Z
    by: alex
  - to: in-progress
    at: 2026-12-07T23:40:47Z
    by: agent-S-0882
  - to: review
    at: 2026-12-08T00:27:06Z
    by: agent-S-0882
  - to: done
    at: 2026-12-08T00:28:22Z
    by: orchestrator
tags: [flai, flaiover]
topics: [kluster, dashboard]
touches: [flai/internal/kluster/request.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/kluster_test.go, design/system/kluster.md, flaiover/src/lib/server/repo.ts, flaiover/src/routes/api/kluster/checks/+server.ts, flaiover/src/routes/api/kluster/checks/checks.test.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, flaiover/src/lib/components/DeploymentRow.svelte, flaiover/src/lib/components/DeploymentRow.svelte.test.ts, docs/users/flaiover.md, design/issues/I-0448-the-deployments-page-s-run-checks-drops-kluster-checks-s-answer-so-a-click.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2788
  priced_by: harness
  turns:
    - day: 2026-12-07
      ceremony: 1
      work: 14
    - day: 2026-12-08
      ceremony: 3
      work: 14
  models:
    - model: claude-opus-5-5
      input: 208
      output: 52133
      cache_read: 12094833
      cache_write: 532884
      cost: 6.9181
  strategic:
    - kind: planner
      seconds: 168
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 62
          output: 16585
          cache_read: 4298318
          cache_write: 166457
          cost: 2.5233
    - kind: orchestrator
      seconds: 107
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 42
          output: 346
          cache_read: 1245059
          cache_write: 212411
          cost: 0.4808
        - model: claude-sonnet-5-5
          input: 6
          output: 108
          cache_read: 43541
          cache_write: 40674
          cost: 0.0701
cost_of_delay:
  inputs:
    time_lost_per_cycle: 20m
    by: flai
    at: 2026-12-07T23:36:35Z
  value: 50
  by: planner-S-0882
  at: 2026-12-07T23:38:42Z
forecast:
  duration: 1h
  delivery: 2026-12-08T00:46:00Z
  basis: flai forecast's 35m (median 122 s per unit over 94 done large-band remediation stories on claude-opus-5-5, size 17), raised to 1h because the change spans flai and flaiover, so the close-out runs flai's integration and smoke tiers and flaiover's tiers too
  by: planner-S-0882
  at: 2026-12-07T23:38:42Z
finalized:
  by: alex
  at: 2026-12-07T23:36:48Z
---
# S-0882 The deployments page's Run checks drops kluster.checks's answer, so a click answered with a running job or queuing nothing looks like it did nothing

## Goal

This story remediates [I-0448](../../../design/issues/I-0448-the-deployments-page-s-run-checks-drops-kluster-checks-s-answer-so-a-click.md), "The deployments page's Run checks drops kluster.checks's answer, so a click answered with a running job or queuing nothing looks like it did nothing". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0448 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0448 is closed with `flai issue close I-0448 --reason` saying what fixed it

## Tasks
- T-3738 flai serve answers a checks request with the checks log and the kind of the job that answered it
- T-3739 The Deployments page shows kluster.checks's answer after Run checks and says up front that in review it queues nothing
- T-3740 Close I-0448 with what fixed it

## Notes

Cost of delay inputs set by flai from I-0448. time_lost_per_cycle 20m: 20m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-07T23:00:45Z, 0 days before this story; under one cycle counts as one).

### Planning

Proposed solution, from I-0448's one instance and its stated expectation:

- flai serve's `klusterPass.found` answers a checks request with the checks runs' log folder (`logOf(kluster.KindChecks, ...)`), not the namespace's deploy log folder. `kluster.Answer` and the host API's `KlusterAsked` gain `job_kind`, the kind of the job that answered (`deploy` or `checks`), so a checks request answered by a deploy job says the checks run as that deploy's tail.
- `/api/kluster/checks` returns kluster.checks's answer beside the deployments it returns now. The Deployments page shows that answer after a click: queued or not, the job and its kind, and the jobs ahead; or the record's outcome, commit, and checks log; or the held reason.
- For a story in review, `DeploymentRow` says beside **Run checks** that in review flai serve runs the checks itself, so the click queues nothing and shows the job or the record.

Touches, and where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/serve/kluster_requests.go`, `flaiover/src/routes/api/kluster/checks/+server.ts`, `flaiover/src/routes/ops/deployments/+page.svelte` | design: I-0448 names `found()`, the endpoint, and `act('checks')` |
| `flai/internal/serve/kluster_requests_test.go`, `flaiover/src/routes/ops/deployments/deployments.svelte.test.ts`, `flai/internal/kluster/request.go`, `flaiover/src/lib/server/repo.ts`, `flai/internal/hostapi/kluster.go`, `flaiover/src/lib/components/DeploymentRow.svelte` | co-change: `flai touches suggest` from the three paths above, 10 to 35% |
| `flai/internal/hostapi/kluster_test.go`, `flaiover/src/routes/api/kluster/checks/checks.test.ts`, `flaiover/src/lib/components/DeploymentRow.svelte.test.ts` | layout: the tests beside the changed files |
| `design/system/kluster.md` | design: § The requests and § The host methods list the answer's fields; § The Deployments page describes Run checks |
| `docs/users/flaiover.md` | design: its Deploy, Run checks, Teardown, and Promote paragraph says what Run checks does |
| `design/issues/I-0448-…md` | criterion 2: `flai issue close` writes it |

No folder touches. No `after`: the story reads nothing another open story writes.

Figures:

- Forecast 1h, raised from `flai forecast`'s 35m. The change spans flai and flaiover, so the close-out runs flai's integration and smoke tiers and flaiover's tiers too.
- Cost of delay value 50 USD a week, as `flai cod` works it out from the operator's input: 20m lost per 168h cycle at 150 USD an hour. Kept unchanged.

### Accepted by the orchestrator

- Verified: ec8cb93f1373a7d9fff6c6456e54f6603fd51572
- At: 2026-12-08T00:28:22Z

Verdict: S-0882 meets both acceptance criteria, with reproducing tests across flai and flaiover, and the close-out passed at the branch head.
- 1: flai/internal/kluster/request.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/kluster_test.go, flaiover/src/lib/server/repo.ts, flaiover/src/routes/api/kluster/checks/+server.ts, flaiover/src/routes/api/kluster/checks/checks.test.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, flaiover/src/lib/components/DeploymentRow.svelte, flaiover/src/lib/components/DeploymentRow.svelte.test.ts, design/system/kluster.md, docs/users/flaiover.md
- 2: design/issues/I-0448-the-deployments-page-s-run-checks-drops-kluster-checks-s-answer-so-a-click.md, design/issues/summary.md
