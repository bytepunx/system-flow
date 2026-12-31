---
id: S-1105
type: story
nature: remediation
title: The MCP verify tool says flai serve is not running while it runs, and the request never reaches its journal
status: ready
owner: alex
created: 2026-12-30T15:04:50Z
updated: 2026-12-31T04:41:11Z
transitions:
  - to: ready
    at: 2026-12-31T04:41:11Z
    by: alex
tags: [cli]
topics: [workflow, acceptance]
touches: [flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/statejob.go, flai/internal/serve/lane.go, flai/internal/serve/lane_test.go, flai/internal/serve/lane_land.go, flai/internal/serve/serve.go, flai/internal/serve/serve_test.go, flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/mcpserver/verify.go, flai/internal/mcpserver/verify_test.go, flai/cmd/mcp.go, flai/cmd/mcp_http.go, flai/cmd/verify.go, flai/cmd/verify_test.go, flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, design/adrs/README.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/index.md, design/issues/I-0572-the-mcp-verify-tool-says-flai-serve-is-not-running-while-it-runs-and-the.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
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
      seconds: 118
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 18
          output: 92
          cache_read: 924221
          cache_write: 146355
          cost: 1.3625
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
  delivery: 2027-01-01T03:49:00Z
  basis: "Its own forecast of 2h3m; 19th in the pull order with an in-progress limit of 2, behind S-1099, S-1098, S-1100, S-1102, S-1096, S-0241, S-1014, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007 and S-1104."
  by: flai
  at: 2026-12-31T04:38:27Z
finalized:
  by: alex
  at: 2026-12-31T04:41:07Z
---
# S-1105 The MCP verify tool says flai serve is not running while it runs, and the request never reaches its journal

## Goal

This story remediates [I-0572](../../../design/issues/I-0572-the-mcp-verify-tool-says-flai-serve-is-not-running-while-it-runs-and-the.md), "The MCP verify tool says flai serve is not running while it runs, and the request never reaches its journal". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0572 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0572 is closed with `flai issue close I-0572 --reason` saying what fixed it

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
