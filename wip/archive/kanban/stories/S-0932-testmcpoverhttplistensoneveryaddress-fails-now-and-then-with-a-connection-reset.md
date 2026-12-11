---
id: S-0932
type: story
nature: remediation
title: TestMCPOverHTTPListensOnEveryAddress fails now and then with a connection reset by peer on its second address
status: done
owner: alex
created: 2026-12-11T04:44:21Z
updated: 2026-12-11T06:19:41Z
transitions:
  - to: ready
    at: 2026-12-11T04:56:39Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-11T04:56:44Z
    by: agent-S-0932
  - to: review
    at: 2026-12-11T06:18:10Z
    by: agent-S-0932
  - to: done
    at: 2026-12-11T06:19:41Z
    by: orchestrator
tags: []
topics: [testing]
touches: [flai/cmd/mcp_http_test.go, design/issues/I-0466-testmcpoverhttplistensoneveryaddress-fails-now-and-then-with-a-connection-reset.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4891
  priced_by: harness
  turns:
    - day: 2026-12-11
      ceremony: 1
      test_runs: 6
      work: 46
  models:
    - model: claude-opus-5-5
      input: 112
      output: 33397
      cache_read: 15235787
      cache_write: 312022
      cost: 6.2117
  strategic:
    - kind: planner
      seconds: 176
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 56
          output: 283
          cache_read: 4956386
          cache_write: 73765
          cost: 0.3446
        - model: claude-opus-5-5
          input: 100
          output: 18411
          cache_read: 7667106
          cache_write: 182581
          cost: 3.4785
    - kind: orchestrator
      seconds: 173
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 31
          output: 212
          cache_read: 1073549
          cache_write: 206068
          cost: 0.4418
        - model: claude-sonnet-5-5
          input: 6
          output: 44
          cache_read: 46831
          cache_write: 36467
          cost: 0.0701
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: flai
    at: 2026-12-11T04:44:21Z
  value: 37.5
  by: planner-S-0932
  at: 2026-12-11T04:54:38Z
forecast:
  duration: 1h
  delivery: 2026-12-11T06:00:00Z
  basis: "flai forecast's 20m (164 s per unit of size times 7) tripled: the reset shows only under the whole flai/cmd suite's load, so finding its cause takes repeated package runs of several minutes each before the fix and its test"
  by: planner-S-0932
  at: 2026-12-11T04:54:38Z
finalized:
  by: alex
  at: 2026-12-11T04:46:38Z
---
# S-0932 TestMCPOverHTTPListensOnEveryAddress fails now and then with a connection reset by peer on its second address

## Goal

This story remediates [I-0466](../../../design/issues/I-0466-testmcpoverhttplistensoneveryaddress-fails-now-and-then-with-a-connection-reset.md), "TestMCPOverHTTPListensOnEveryAddress fails now and then with a connection reset by peer on its second address". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0466 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0466 is closed with `flai issue close I-0466 --reason` saying what fixed it

## Tasks
- T-3956 Find what resets the every-address test's request to 127.0.0.2 under the suite's load, and propose the fix
- T-3957 Fix what resets the every-address test's request, with a test that reproduces the cause
- T-3959 Close I-0466 with a reason naming its cause and the fix

## Notes

Cost of delay inputs set by flai from I-0466. time_lost_per_cycle 15m: 15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-11T03:40:18Z, 0 days before this story; under one cycle counts as one).

### Planning

`flai touches suggest` found nothing to start from, since the story declared no touches. Seeded with the test and the server it runs, its co-change list holds the MCP server's feature files (`flai/internal/mcpserver/server.go` 59%, `flai/cmd/mcp.go` 54%), which changed with features, not with this test's flakes, so none is taken. Touches, file by file, no folder:

| Touch | From | Why |
|-------|------|-----|
| `flai/cmd/mcp_http_test.go` | design (I-0466), layout | `TestMCPOverHTTPListensOnEveryAddress`, whose first `http.Get` to `127.0.0.2` was reset (line 832 at 9f29cbc58), and its helpers `needSecondLoopback`, `listenerGone`, and `accepts`, which listen on and dial `127.0.0.2` from other parallel tests |
| `flai/cmd/mcp_http.go` | layout | `listenMCP` binds the second address on the port the first picked, and `srv.Serve` starts on each listener only after the state the test reads is written; a fix lands here if the reset is the server's |
| `flai/cmd/serve_mcp_test.go` | layout | its `needLoopback2` and held ports listen on `127.0.0.2` in parallel with the test, a candidate for what reset the request |
| `design/issues/I-0466-…md` | design (criterion 2) | `flai issue close I-0466 --reason` writes it |
| `design/issues/summary.md` | design (criterion 2) | regenerated when the issue closes |

Figures:

- Forecast 1h, from `flai forecast`'s 20m (164 s per unit of size over 81 done remediation stories, times size 7: 2 criteria, 5 touches), tripled. I-0466 says the test passed 20 times in a row alone and fails only under the whole suite's load, so finding the cause takes repeated runs of the `flai/cmd` package, several minutes each, before the fix and its test. Delivery 2026-12-11T06:00:00Z, `flai forecast`'s delivery moved by the 40 minutes added.
- Cost of delay 37.50 USD a week, as `flai cod` works it from the input flai set from I-0466: 15m lost per 168h cycle at 150 USD an hour, one cycle a week. It stands: each occurrence costs a close-out run again, as I-0466 records, and one occurrence is all the issue has counted.

No `after`: the story reads nothing another open story writes.

### Accepted by the orchestrator

- Verified: 5f407f767f5c61369e548af3e9585efcece9c370
- At: 2026-12-11T06:19:41Z

Verdict: Both criteria are met at 5f407f767f5c, with a plausible, evidenced root cause, a test-only fix that keeps the test's purpose, and stress runs recorded in the narrative.

- 1: flai/cmd/mcp_http_test.go
- 2: design/issues/I-0466-testmcpoverhttplistensoneveryaddress-fails-now-and-then-with-a-connection-reset.md, design/issues/summary.md
