---
id: S-1079
type: story
nature: remediation
title: flaiover's write tests tear the main checkout's .flai-cache/serve/requests.json through its shared temp file
status: done
owner: alex
created: 2026-12-29T17:26:42Z
updated: 2026-12-29T19:57:56Z
transitions:
  - to: ready
    at: 2026-12-29T17:31:27Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-29T18:05:25Z
    by: agent-S-1079
  - to: review
    at: 2026-12-29T19:54:34Z
    by: system-flow
  - to: validate
    at: 2026-12-29T19:57:05Z
    by: flai
  - to: done
    at: 2026-12-29T19:57:56Z
    by: alex
tags: [flai]
topics: [cli, dashboard, go, testing]
touches: [flai/internal/serve/requests.go, flai/internal/serve/requests_test.go, flai/internal/serve/serve.go, flai/internal/serve/restart_test.go, flaiover/src/lib/server/testing.ts, flaiover/src/lib/server/testing.test.ts, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/issues/I-0539-flaiover-s-write-tests-tear-the-main-checkout-s-flai-cache-serve-requests-json.md, design/issues/summary.md, design/issues/I-0578-testastorysentbackfromthelaneontheoperatorsreplygetsitsagentonce-fails-when-go.md, docs/operators/index.md, docs/operators/runbooks/backup.md, design/issues/I-0577-testastorysentbackontheoperatorsreplygetsitsagentinitssessiononce-fails-in-a.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 6555
  priced_by: harness
  turns:
    - day: 2026-12-29
      test_runs: 11
      work: 97
  subagents:
    - type: verifier
      runs: 3
      calls: 28
      cost: 1.2473
      last: 2026-12-29T19:53:04Z
  models:
    - model: claude-opus-5-6
      input: 1957
      output: 56250
      cache_read: 16656289
      cache_write: 522727
      cost: 8.6459
    - model: claude-sonnet-5-6
      input: 62
      output: 34569
      cache_read: 1828279
      cache_write: 287478
      cost: 1.2473
  strategic:
    - kind: planner
      seconds: 201
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 50
          output: 21806
          cache_read: 6648864
          cache_write: 292165
          cost: 5.8588
    - kind: orchestrator
      seconds: 151
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 24
          output: 132
          cache_read: 990946
          cache_write: 112752
          cost: 1.3477
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h10m
    by: flai
    at: 2026-12-29T17:26:42Z
  value: 175
  by: planner-S-1079
  at: 2026-12-29T17:30:22Z
forecast:
  duration: 34m
  delivery: 2026-12-29T18:16:00Z
  basis: "Its own forecast of 34m; 1st in the pull order with an in-progress limit of 4, behind S-1014, S-1065, S-1071 and S-1075."
  by: flai
  at: 2026-12-29T17:36:58Z
finalized:
  by: alex
  at: 2026-12-29T17:30:46Z
evidence:
  - criterion: The cause I-0539 describes no longer occurs, with a test that reproduces it where one fits
    commit: 789233e7f41bc699cd134330480fcc1869d2cf45
    files: [flai/internal/serve/requests.go, flai/internal/serve/serve.go, flai/internal/serve/restart_test.go, flai/internal/serve/requests_test.go, flaiover/src/lib/server/testing.ts, flaiover/src/lib/server/testing.test.ts]
    test: "TestRequestsKeepEveryRecordOfManyProcesses and TestWriteOfManyProcessesLeavesAWholeFile, and testing.test.ts, each seen to fail without its change; the close-out passed at 789233e7f"
    by: agent-S-1079
    at: 2026-12-29T19:54:25Z
  - criterion: "I-0539 is closed with `flai issue close I-0539 --reason` saying what fixed it"
    commit: 789233e7f41bc699cd134330480fcc1869d2cf45
    files: [design/issues/I-0539-flaiover-s-write-tests-tear-the-main-checkout-s-flai-cache-serve-requests-json.md, design/issues/summary.md]
    test: "I-0539 reads status: closed with both fixes named, and summary.md no longer lists it as open"
    by: agent-S-1079
    at: 2026-12-29T19:54:25Z
---
# S-1079 flaiover's write tests tear the main checkout's .flai-cache/serve/requests.json through its shared temp file

## Goal

This story remediates [I-0539](../../../design/issues/I-0539-flaiover-s-write-tests-tear-the-main-checkout-s-flai-cache-serve-requests-json.md), "flaiover's write tests tear the main checkout's .flai-cache/serve/requests.json through its shared temp file". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0539 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0539 is closed with `flai issue close I-0539 --reason` saying what fixed it

## Tasks
- T-4621 flai's run records survive several processes writing serve/requests.json at once
- T-4625 Each flaiover test file that runs the built flai has a flai configuration and serve folder of its own
- T-4626 The write tests run at once leave the shared run records alone, and I-0539 is closed

## Notes

Cost of delay inputs set by flai from I-0539. time_lost_per_cycle 1h10m: 14m per occurrence × 5 occurrences ÷ 1 cycle of 168h (first reported 2026-12-24T18:26:20Z, 5 days before this story; under one cycle counts as one).

### Planning

Planned by planner-S-1079 on 2026-12-29, against main at 720212cdf.

The solution proposed, from the issue's instances and the code. There are two faults, and each needs its own fix:

- **The tests write to a shared file.** `flaiAsk` and `shell` in `testing.ts` pass on the caller's `FLAI_CONFIG`, so flai records the tests' runs in the serve folder beside that configuration. T-4625 gives each test file a configuration of its own.
- **flai's write of that file is not safe across processes.** `Dir.Requests` locks within one process only, and `Dir.write` uses one fixed temporary name. T-4621 adds a lock file and a temporary file per write. This matters beyond the tests, since flai serve and any `flai hostapi` can write the file at once.

T-4625 alone would stop the tests damaging the file. T-4621 alone would stop the damage, but would leave the tests' records among the operator's.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `requests.go`, `serve.go` | Goal: I-0539 names `Dir.write` and `requestsMu` |
| `requests_test.go`, `restart_test.go` | Layout: the records' tests, and the package's `TestMain` with its test of several processes |
| `testing.ts` | Layout: where the tests start the built flai, as I-0543 also says |
| `testing.test.ts` | Criterion 1: a new test file |
| `flai-cli.md`, `flaiover-dashboard.md` | Design: they describe `serve/requests.json` and `flaiAsk`. The first is a co-change too |
| I-0539's file and `design/issues/summary.md` | Criterion 2 |

Not taken:

- `flai/cmd/serve.go`, `flai/cmd/serve_actions.go`, `flai/internal/hostapi/writes.go`, and `flai/internal/serve/agents.go`, the strongest co-changes: `Requests` keeps its signature, and its callers already refuse a write they cannot record.
- `docs/operators/index.md`: what it says of `requests.json` stays true. A damaged file is still refused until the operator removes it.
- `writes.test.ts`, `lane.test.ts`, and `suites.test.ts`: they set `FLAI_CONFIG` themselves and put it back, which still works.
- `flai/internal/host/host.go`, `flai/internal/inbox/inbox.go`, `flai/cmd/mcp_http.go`, and `flai/cmd/dashboard_watch.go` write through a fixed temporary name too. No instance of I-0539 concerns them.

No folder touch, and no `after`: the story reads no other story's output. S-1080 remediates I-0543, which has the same cause, and the plan's thread proposes to fold it into this story.

The tag `flai` names the component the story delivers to: flaiover changes only in its tests.

Tasks in two layers. T-4621 and T-4625 wait for nothing, share no file, and can run together. T-4626 waits for both.

Figures:

- Forecast 34m, as `flai forecast` works it out at size 12 (2 criteria, 10 touches). It stands: two small changes, each with a pattern in the tree to follow, and the tests that reproduce the fault are most of the work. Before the touches were written it said 6m, at size 2. Delivery is flai's.
- Cost of delay 175.00 USD a week, as `flai cod` works it out from 1h10m of time lost per cycle at `planning.hour_rate` 150. It stands, and is likely low: the same fault stopped S-1071's and S-1075's close-outs on 2026-12-29 (TH-1708, TH-1710), which I-0539 does not count.
- 2026-12-29T19:57:05Z: moved to validate: approved by alex at 2026-12-29T19:56:14Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
