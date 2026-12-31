---
id: S-1105
type: story
nature: remediation
title: The MCP verify tool says flai serve is not running while it runs, and the request never reaches its journal
status: done
owner: alex
created: 2026-12-30T15:04:50Z
updated: 2026-12-31T23:55:09Z
transitions:
  - to: ready
    at: 2026-12-31T04:41:11Z
    by: alex
  - to: in-progress
    at: 2026-12-31T18:02:24Z
    by: agent-S-1105
  - to: review
    at: 2026-12-31T23:38:53Z
    by: system-flow
  - to: validate
    at: 2026-12-31T23:42:41Z
    by: flai
  - to: done
    at: 2026-12-31T23:55:09Z
    by: orchestrator
blocked:
  - from: 2026-12-31T18:02:26Z
    until: 2026-12-31T23:22:58Z
    reason: awaiting the operator on TH-1785
tags: [cli]
topics: [workflow, acceptance]
touches: [flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/statejob.go, flai/internal/serve/lane.go, flai/internal/serve/lane_test.go, flai/internal/serve/lane_land.go, flai/internal/serve/serve.go, flai/internal/serve/serve_test.go, flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/mcpserver/verify.go, flai/internal/mcpserver/verify_test.go, flai/cmd/mcp.go, flai/cmd/mcp_http.go, flai/cmd/verify.go, flai/cmd/verify_test.go, flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, design/adrs/README.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/index.md, design/issues/I-0572-the-mcp-verify-tool-says-flai-serve-is-not-running-while-it-runs-and-the.md, design/issues/summary.md, flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/jobwait.go, flai/internal/serve/jobwait_test.go, flai/internal/serve/landsync.go, flai/internal/serve/landsync_test.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/suites_e2e_test.go, design/adrs/0430-the-asker-of-a-close-out-is-told-flai-serve-is-not-running-only-when-it-is-not.md, flai/cmd/accept.go, flai/internal/mcpserver/server.go, design/system/workflow.md]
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
  seconds: 3492
  priced_by: harness
  turns:
    - day: 2026-12-31
      test_runs: 2
      work: 57
  subagents:
    - type: general-purpose
      runs: 2
      calls: 32
      cost: 5.6282
      last: 2026-12-31T18:04:23Z
    - type: verifier
      runs: 3
      calls: 25
      cost: 1.692
      last: 2026-12-31T23:31:56Z
  models:
    - model: claude-opus-5-6
      input: 3947
      output: 139953
      cache_read: 16451357
      cache_write: 1332449
      cost: 14.7888
    - model: claude-sonnet-5-6
      input: 56
      output: 33450
      cache_read: 2698458
      cache_write: 434998
      cost: 1.692
  strategic:
    - kind: planner
      seconds: 243
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 38
          output: 22895
          cache_read: 3515203
          cache_write: 269895
          cost: 3.3203
    - kind: orchestrator
      seconds: 266
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 42
          output: 296
          cache_read: 2054554
          cache_write: 289936
          cost: 2.9963
        - model: claude-sonnet-5-6
          input: 18
          output: 109
          cache_read: 557279
          cache_write: 112057
          cost: 0.3501
cost_of_delay:
  inputs:
    time_lost_per_cycle: 25m
    by: flai
    at: 2026-12-30T15:04:50Z
  value: 62.5
  by: planner-S-1105
  at: 2026-12-30T15:18:29Z
forecast:
  duration: 2h3m
  delivery: 2026-12-31T21:33:00Z
  basis: "Its own forecast of 2h3m; 1st in the pull order with an in-progress limit of 1, behind S-1096."
  by: flai
  at: 2026-12-31T13:47:44Z
finalized:
  by: alex
  at: 2026-12-31T04:41:07Z
evidence:
  - criterion: The cause I-0572 describes no longer occurs, with a test that reproduces it where one fits
    commit: 30a9c69da22dcca03205613d6450fd85be2de0f5
    files: [flai/internal/serve/verifyjob.go, flai/internal/serve/lane.go, flai/internal/serve/autoresolve.go, flai/internal/serve/lane_test.go, flai/internal/closeout/closeout.go, flai/internal/serve/serve.go, flai/internal/mcpserver/verify.go, flai/internal/mcpserver/verify_test.go]
    test: TestARequestIsTakenAndAnsweredWhileTheLanesPreflightRuns, TestVerifySaysARunningFlaiServeDidNotTakeTheRequest
    by: agent-S-1105
    at: 2026-12-31T23:38:43Z
  - criterion: "I-0572 is closed with `flai issue close I-0572 --reason` saying what fixed it"
    commit: 30a9c69da22dcca03205613d6450fd85be2de0f5
    files: [design/issues/I-0572-the-mcp-verify-tool-says-flai-serve-is-not-running-while-it-runs-and-the.md, design/issues/summary.md]
    test: "flai check in close-out S-1105-20261231T233149Z; I-0572's status is closed with its reason under Remediation"
    by: agent-S-1105
    at: 2026-12-31T23:38:43Z
---
# S-1105 The MCP verify tool says flai serve is not running while it runs, and the request never reaches its journal

## Goal

This story remediates [I-0572](../../../design/issues/I-0572-the-mcp-verify-tool-says-flai-serve-is-not-running-while-it-runs-and-the.md), "The MCP verify tool says flai serve is not running while it runs, and the request never reaches its journal". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0572 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0572 is closed with `flai issue close I-0572 --reason` saying what fixed it

## Tasks
- T-4766 flai serve takes close-out requests in a loop of their own, so a long look at the lane holds none up
- T-4767 A request that a running flai serve did not take says flai serve runs, not that it is not running
- T-4768 The design and the guides say how a close-out request is taken and refused, and I-0572 is closed

## Notes

Cost of delay inputs set by flai from I-0572. time_lost_per_cycle 25m: 25m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-29T03:07:37Z, 1.5 days before this story; under one cycle counts as one).

### Planning

Planned by planner-S-1105 on 2026-12-30. The plan is summarised on TH-1785, which asks the operator to confirm the solution.

The likely cause, read in the code and not measured. `verifyPass.look` in `flai/internal/serve/verifyjob.go` takes requests last, in one loop with the validating lane's looks. `lookLane` runs the landing's preflight in that loop, and while the preflight holds the lane it runs at each look. `closeout.Ask` withdraws a request not taken within ten seconds, and always says flai serve is not running. The lane was held from 2026-12-29T02:26:15Z (TH-1690), before the refused requests. flai serve's log and journal could not be read from the planner's run, so T-4766 checks the log first.

The proposed solution: requests are taken in a loop of their own, and a refusal says flai serve is not running only when it is not.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `flai/internal/serve/verifyjob.go`, `flai/internal/closeout/closeout.go`, `flai/internal/mcpserver/verify.go` | Goal: the loop, the request, and the tool. |
| `flai/internal/serve/lane.go`, `flai/internal/serve/statejob.go`, `flai/internal/serve/lane_land.go` | Layout: they start jobs or pull stories beside the requests. |
| `flai/internal/serve/serve.go`, `flai/internal/serve/serve_test.go` | Layout: flai serve's status, which says whether it runs and what it serves. |
| `flai/cmd/mcp.go`, `flai/cmd/mcp_http.go` | Layout: they make the MCP server's options. |
| `flai/cmd/verify.go`, `flai/cmd/accept_resolve.go` | Layout: the other two callers of `closeout.Ask`. |
| `verifyjob_test.go`, `closeout_test.go`, `accept_resolve_test.go`, `lane_test.go`, and both `verify_test.go` | Co-change and layout: the tests beside each file. |
| `docs/users/flai-reference.md` | Co-change: generated from the help of `flai verify`. |
| `design/system/flai-cli.md`, `docs/users/flai.md`, `docs/operators/index.md` | Design: they say what a request not taken means. |
| `design/adrs/README.md` | Design: the index row of the ADR that refines ADR-0229 §1. |
| I-0572's file and `design/issues/summary.md` | Criterion 2. |

Left out, with why:

- `flai/internal/serve/resolvejob.go` and its test, co-change 32% and 34%: a rebase and resolve is asked for in the same way, and its job does not change.
- `flai/internal/serve/forgemerge.go` and `flai/internal/kluster/request.go`: their refusals are of the same kind, but I-0572 records none of them.
- The conventions and the template: they say what to do where no flai serve runs, which stays true.

Forecast 2h3m, flai's figure, unchanged. S-1072, S-1074, S-1079, and S-1089 took 1h45m to 2h4m of agent time. Delivery is flai's too.

Cost of delay 62.50 USD a week: flai's figure, unchanged. I-0572 counts one occurrence. TH-1694, TH-1695, and S-1065's narrative show the same refusal at least three more times, so it is a low figure.

No `after`: the story reads no other open story's output.
- 2026-12-31T23:42:41Z: moved to validate: approved by orchestrator at 2026-12-31T23:41:41Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: a0f33d664b4569f98a8b9fde4b3e8bd1680ea243
- Lane: S-1105-20261231T234756Z
- Enqueued verified: 30a9c69da22dcca03205613d6450fd85be2de0f5
- At: 2026-12-31T23:55:09Z

Verdict: both criteria are met at 30a9c69da22dcca03205613d6450fd85be2de0f5, and the diff does what alex confirmed on TH-1785; nothing found is a reason not to accept.

- 1: flai/internal/serve/verifyjob.go, flai/internal/serve/lane.go, flai/internal/serve/lane_land.go, flai/internal/serve/statejob.go, flai/internal/serve/autoresolve.go, flai/internal/serve/landsync.go, flai/internal/serve/serve.go, flai/internal/closeout/closeout.go, flai/internal/mcpserver/verify.go, flai/internal/mcpserver/server.go, flai/cmd/verify.go, flai/cmd/accept_resolve.go, flai/cmd/mcp.go, flai/cmd/mcp_http.go, flai/internal/serve/lane_test.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/serve_test.go, flai/internal/closeout/closeout_test.go, flai/internal/mcpserver/verify_test.go, flai/cmd/verify_test.go, flai/cmd/accept_resolve_test.go
- 2: design/issues/I-0572-the-mcp-verify-tool-says-flai-serve-is-not-running-while-it-runs-and-the.md, design/issues/summary.md
