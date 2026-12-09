---
id: S-0897
type: story
nature: improvement
title: The HTTP MCP server takes an agent's identity from the X-Flai-Agent header or the client name, so any holder of the project's one token is served as any agent
status: done
owner: alex
created: 2026-12-09T00:06:03Z
updated: 2026-12-09T03:53:14Z
transitions:
  - to: ready
    at: 2026-12-09T02:19:04Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-09T02:19:10Z
    by: agent-S-0897
  - to: review
    at: 2026-12-09T03:51:28Z
    by: agent-S-0897
  - to: done
    at: 2026-12-09T03:53:14Z
    by: orchestrator
tags: []
topics: [mcp, security]
touches: [design/adrs, design/adrs/README.md, flai/internal/mcphttp/mcphttp.go, flai/internal/mcphttp/mcphttp_test.go, flai/internal/mcphttp/credential.go, flai/internal/mcphttp/credential_test.go, flai/cmd/mcp_http.go, flai/cmd/mcp_http_test.go, flai/cmd/mcp_http_permission_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, design/system/flai-cli.md, design/system/agent-adapters.md, design/system/strategic-agents.md, docs/operators/index.md, docs/operators/settings.md, docs/users/flai.md, design/issues/I-0416-the-http-mcp-server-takes-an-agent-s-identity-from-the-x-flai-agent-header-or.md, flai/internal/serve/agents.go, flai/internal/serve/agents_state.go, flai/internal/serve/container_test.go, docs/users/flai-reference.md, flai/cmd/mcp.go, design/issues/summary.md, design/system/agent-narrative.md, design/issues/I-0455-the-work-management-convention-says-an-agent-over-http-sends-the-project-token.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 5549
  priced_by: harness
  turns:
    - day: 2026-12-09
      work: 74
  models:
    - model: claude-opus-5-5
      input: 474
      output: 160743
      cache_read: 36434145
      cache_write: 1333910
      cost: 18.2031
  strategic:
    - kind: planner
      seconds: 492
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 100
          output: 46979
          cache_read: 5336223
          cache_write: 174403
          cost: 0.3878
        - model: claude-opus-5-5
          input: 56
          output: 24956
          cache_read: 4138090
          cache_write: 193028
          cost: 2.8712
    - kind: orchestrator
      seconds: 253
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 73
          output: 580
          cache_read: 2553555
          cache_write: 328465
          cost: 0.9658
        - model: claude-sonnet-5-5
          input: 6
          output: 47
          cache_read: 45509
          cache_write: 37442
          cost: 0.0693
    - kind: analyzer
      seconds: 191
      estimated: true
      models:
        - model: claude-fable-5-1
          input: 55
          output: 5532
          cache_read: 391176
          cache_write: 29513
          cost: 0.9652
        - model: claude-fable-5-2
          input: 8
          output: 7072
          cache_read: 799263
          cache_write: 38597
          cost: 1.0604
        - model: claude-haiku-5-5
          input: 35
          output: 14895
          cache_read: 2105039
          cache_write: 49847
          cost: 0.1326
        - model: claude-opus-5-5
          input: 29
          output: 4664
          cache_read: 1264948
          cache_write: 28114
          cost: 0.487
cost_of_delay:
  inputs:
    time_lost_per_cycle: 6m
    by: flai
    at: 2026-12-09T00:06:03Z
  value: 15
  by: planner-S-0897
  at: 2026-12-09T02:16:44Z
forecast:
  duration: 2h
  delivery: 2026-12-09T04:40:00Z
  basis: flai forecast's 43m (112 s per unit over 210 large improvement stories, size 23) raised to 2h for an ADR amending three others and a security change across three Go packages, flai serve's hand-off, and six design and docs files in five tasks over four layers.
  by: planner-S-0897
  at: 2026-12-09T02:16:44Z
finalized:
  by: orchestrator
  at: 2026-12-09T02:18:19Z
---
# S-0897 The HTTP MCP server takes an agent's identity from the X-Flai-Agent header or the client name, so any holder of the project's one token is served as any agent

## Goal

This story remediates [I-0416](../../../design/issues/I-0416-the-http-mcp-server-takes-an-agent-s-identity-from-the-x-flai-agent-header-or.md), "The HTTP MCP server takes an agent's identity from the X-Flai-Agent header or the client name, so any holder of the project's one token is served as any agent", which the analyses in [2026-11-27-all.md](../../../design/analysis/2026-11-27-all.md) and [2026-12-02-all.md](../../../design/analysis/2026-12-02-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0416 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0416 is closed with `flai issue close I-0416 --reason` saying what fixed it

## Tasks
- T-3822 Decide in an ADR how the HTTP MCP server knows who calls, in place of the X-Flai-Agent header
- T-3823 The HTTP MCP server takes the caller's name from a credential bound to it, and serves the project token's caller unbound
- T-3824 Only a bound caller gets the orchestrator role or auto-approve over HTTP, and the role is checked against the live run at each call
- T-3825 flai serve hands each run the credential bound to its agent name in FLAI_MCP_TOKEN, never the project token
- T-3826 Describe the bound MCP credential in the design and docs, and close I-0416

## Notes

The analyzer found I-0416: the analyses the goal links give its evidence.

Cost of delay inputs set by flai from I-0416. time_lost_per_cycle 6m: 5m per occurrence × 2 occurrences ÷ 1.6 cycles of 168h (first reported 2026-11-27T22:46:58Z, 11.1 days before this story).

Strategic usage carried over from I-0416: analyzer 3m11s, 2.6452 USD.

### Planning

Proposed fix, for the ADR task to decide: `flai serve` hands each run it starts a credential bound to the run's agent name, derived from the project token, in `FLAI_MCP_TOKEN` in place of the project token. The HTTP server takes the caller's name from that credential, not from `X-Flai-Agent`. The project token, which `flai mcp token` prints for a session started by hand, still admits a caller under the name it claims, but that caller gets no orchestrator role and no auto-approve. The orchestrator role is checked against flai serve's live run at each call, not once when the pooled server is built.

Touches, by source:

- Declared: none.
- Co-change (`flai touches suggest` from `flai/internal/mcphttp/mcphttp.go`, `flai/cmd/mcp_http.go`, `flai/internal/serve/agents_start.go`): `flai/internal/mcpserver/server.go` (57%), `flai/cmd/mcp_http_test.go`, `flai/internal/mcpserver/server_test.go`, `flai/internal/serve/agents_test.go`, `docs/operators/settings.md`, `docs/users/flai.md`, `design/system/flai-cli.md`. Left out: `flai/cmd/mcp.go`, `flai/internal/mcpserver/folder.go` (the stdio and folder servers take no role from a header), and the hostapi and serve-actions files (no path from I-0416 reaches them).
- Design, from I-0416's Impact and the explorer's read of the code: `flai/internal/mcphttp/mcphttp.go` (`ServeHTTP`, the bearer check, the per-name pool), `flai/cmd/mcp_http.go` (`mcpHTTPRole`, `NewServer`), `flai/cmd/mcp_http_permission_test.go` and `flai/internal/mcpserver/permission.go` (auto-approve takes the same claimed name, ADR-0243), `flai/internal/serve/agents_start.go` (`mcpEnv` hands the project token to every run), and the design and docs sections that describe the token and the header: `design/system/agent-adapters.md`, `design/system/strategic-agents.md` § In a container, `docs/operators/index.md` § MCP over HTTP. The issue file is closed by the last task.
- Layout: `flai/internal/mcphttp/credential.go` and `credential_test.go`, new files for the bound credential.
- Folder touch kept: `design/adrs/`, because the first task adds an ADR whose number and file name flai allocates only when it is written; `design/adrs/README.md` is the generated index it updates.

Forecast: `flai forecast` gave 2m before the touches were set (size 2) and 43m after (112 s per unit over 210 large improvement stories, size 23). Raised to 2h: the work is an ADR that amends ADR-0216, ADR-0243, and ADR-0278, then a security change across `mcphttp`, `cmd`, `mcpserver`, and `serve`, each with a test that reproduces the cause, then six design and docs files, in five tasks over four layers that run mostly one after another. Delivery follows: about 04:40Z on 2026-12-09, flai's 03:20Z plus the added time.

Cost of delay: `flai cod` gives 15 USD a week from the input time_lost_per_cycle 6m at 150 USD an hour. Written as the value; it stands: no occurrence has been observed, so the input measures the analyzer's reading, not lost work. The exposure is a security one that no input yet prices; a penalty_per_week would be the operator's to set.

No `after`: the story reads no output of another open story.

### Accepted by the orchestrator

- Verified: ec3eae2620fd21cc4169ce2241b0f995d9a69a3c
- At: 2026-12-09T03:53:14Z

Verdict: pass at ec3eae2620fd21cc4169ce2241b0f995d9a69a3c; close-out passed every step, integration and smoke included.
- 1: flai/internal/mcphttp/credential.go, flai/internal/mcphttp/credential_test.go, flai/internal/mcphttp/mcphttp.go, flai/internal/mcphttp/mcphttp_test.go, flai/cmd/mcp_http.go, flai/cmd/mcp_http_test.go, flai/cmd/mcp_http_permission_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents.go, flai/internal/serve/agents_state.go, flai/internal/serve/agents_test.go, design/adrs/0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md
- 2: design/issues/I-0416-the-http-mcp-server-takes-an-agent-s-identity-from-the-x-flai-agent-header-or.md, design/issues/summary.md
