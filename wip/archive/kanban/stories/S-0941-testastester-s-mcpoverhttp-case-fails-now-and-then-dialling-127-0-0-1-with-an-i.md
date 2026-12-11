---
id: S-0941
type: story
nature: remediation
title: TestAsTester's MCPOverHTTP case fails now and then dialling 127.0.0.1 with an i/o timeout
status: done
owner: alex
created: 2026-12-11T17:54:11Z
updated: 2026-12-11T19:58:16Z
transitions:
  - to: ready
    at: 2026-12-11T19:16:52Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-11T19:16:56Z
    by: agent-S-0941
  - to: review
    at: 2026-12-11T19:56:33Z
    by: agent-S-0941
  - to: done
    at: 2026-12-11T19:58:16Z
    by: orchestrator
tags: [flai, test]
topics: [testing]
touches: [flai/cmd/mcp_http_test.go, design/issues/I-0467-testastester-s-mcpoverhttp-case-fails-now-and-then-dialling-127-0-0-1-with-an-i.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2385
  priced_by: harness
  turns:
    - day: 2026-12-11
      ceremony: 2
      test_runs: 4
      work: 46
  models:
    - model: claude-opus-5-5
      input: 198
      output: 51719
      cache_read: 16384780
      cache_write: 477570
      cost: 7.5623
  strategic:
    - kind: planner
      seconds: 317
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 52
          output: 41679
          cache_read: 2123113
          cache_write: 143028
          cost: 0.1919
        - model: claude-opus-5-5
          input: 188
          output: 20114
          cache_read: 20726596
          cache_write: 259482
          cost: 6.8666
    - kind: orchestrator
      seconds: 148
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 44
          output: 338
          cache_read: 1647396
          cache_write: 280854
          cost: 0.6714
        - model: claude-sonnet-5-5
          input: 6
          output: 53
          cache_read: 38791
          cache_write: 24921
          cost: 0.0538
cost_of_delay:
  inputs:
    time_lost_per_cycle: 8m
    by: flai
    at: 2026-12-11T17:54:11Z
  value: 20
  by: planner-S-0941
  at: 2026-12-11T19:15:37Z
forecast:
  duration: 1h
  delivery: 2026-12-11T20:21:00Z
  basis: "flai forecast's 6m (175 s per unit over 31 remediation stories, size 2 with no touches) raised to 1h, as for S-0932's like flake: the cause shows only under load, so finding it takes repeated runs of flai/cmd, minutes each."
  by: planner-S-0941
  at: 2026-12-11T19:16:20Z
finalized:
  by: orchestrator
  at: 2026-12-11T19:16:27Z
---
# S-0941 TestAsTester's MCPOverHTTP case fails now and then dialling 127.0.0.1 with an i/o timeout

## Goal

This story remediates [I-0467](../../../design/issues/I-0467-testastester-s-mcpoverhttp-case-fails-now-and-then-dialling-127-0-0-1-with-an-i.md), "TestAsTester's MCPOverHTTP case fails now and then dialling 127.0.0.1 with an i/o timeout". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0467 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0467 is closed with `flai issue close I-0467 --reason` saying what fixed it

## Tasks
- T-4030 Find what stalls testMCPOverHTTP's dial to 127.0.0.1 under load, and propose the fix
- T-4033 Fix what stalls testMCPOverHTTP's dial, with a test that reproduces the cause
- T-4034 Close I-0467 with a reason naming its cause and the fix

## Notes

Cost of delay inputs set by flai from I-0467. time_lost_per_cycle 8m: 8m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-11T05:25:27Z, 0.5 days before this story; under one cycle counts as one).

### Planning

`flai touches suggest` found nothing to start from, since the story declared no touches. Seeded with `flai/cmd/mcp_http_test.go`, its co-change list holds the HTTP MCP server's feature files (`flai/cmd/mcp_http.go` 60%, `flai/internal/mcpserver/server.go` 27%, `flai/cmd/mcp.go` 20%, `flai/internal/mcphttp/mcphttp.go` 20%), which changed with features, not with this test's flakes; only `flai/cmd/mcp_http.go` is taken, as the server the test starts. Touches, file by file, no folder:

| Touch | From | Why |
|-------|------|-----|
| `flai/cmd/mcp_http_test.go` | design (I-0467), layout | `testMCPOverHTTP`, whose `client.Connect` (line 123 on main; the issue's line 113 is S-0940's tree) timed out dialling the server's `127.0.0.1` URL, its `mcpBearer` transport over `http.DefaultTransport` with its 30 s dial bound, and S-0932's `loopbackTransport` helper |
| `flai/cmd/mcp_http.go` | co-change, layout | `flai mcp http` listens (`listenMCP`) and writes the state the test polls before `srv.Serve`; a fix lands here only if the stall is the server's, which T-4030 asks about before the fix |
| `design/issues/I-0467-…md` | design (criterion 2) | `flai issue close I-0467 --reason` writes it |
| `design/issues/summary.md` | design (criterion 2) | regenerated when the issue closes |

What the plan rests on, read before it was written: the dial has no deadline but the 30 s of `http.DefaultTransport`, so an `i/o timeout` means a SYN or SYN-ACK went unanswered for 30 s, not a refusal or a reset. The state file is written after `net.Listen`, so a client that reads it is queued in the backlog and not refused, and no stale state is possible in a test's own temporary project. S-0932 (done) found that on this WSL2 host with mirrored networking a connection from 127.0.0.1 to 127.0.0.1 goes out to Windows and back in both directions, and counted no reset on that path; it counted no timeouts. D-0444 says a dial to a closed local port on this host hangs to the connect timeout rather than being refused, and D-0492 gives the load that reproduces such flakes. The close-out runs `flai/cmd` with `GOMAXPROCS=1` and `-p 1`, so the load in I-0467 came from another process, not from `TestAsTester`'s parallel subtests.

Figures:

- Forecast 1h, from `flai forecast`'s 6m (175 s per unit of size over 31 done remediation stories on claude-opus-5-5, times size 2: 2 criteria, 0 touches), raised to the hour S-0932 was planned for, the like flake of the same test file (I-0466). The timeout came once at a load average of about 12 with another story's suite running, and a run again passed, so finding the cause takes repeated runs of the `flai/cmd` package under load, several minutes each, before the fix and its test. Delivery 2026-12-11T20:21:00Z, `flai forecast`'s 19:27 moved by the 54 minutes added.
- Cost of delay 20.00 USD a week, as `flai cod` works it from the input flai set from I-0467: 8m lost per 168h cycle at 150 USD an hour, one cycle a week. It stands: each occurrence costs a close-out or a `flai test` run again, as I-0467 records, and one occurrence is all the issue has counted.
- Topic `testing` added: every task works on a test's reliability.

Tasks, in three layers, each reading what the one before found or made: T-4030 finds the cause and proposes the fix, T-4033 builds it with its test, T-4034 closes I-0467.

No `after`: the story reads nothing another open story writes. S-0932 is done; its narrative's `## Decisions` is a lead for T-4030, not an output this story waits for.

### Accepted by the orchestrator

- Verified: 280e472850155348f007b892da87d1b7b3065225
- At: 2026-12-11T19:58:16Z

Verdict: Accept. Both criteria are met at 280e472, with the cause inferred and not measured, as the issue's closing reason states.
- 1: flai/cmd/mcp_http_test.go
- 2: design/issues/I-0467-testastester-s-mcpoverhttp-case-fails-now-and-then-dialling-127-0-0-1-with-an-i.md, design/issues/summary.md
