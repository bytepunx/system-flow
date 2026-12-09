---
id: T-3824
type: task
nature: improvement
title: Only a bound caller gets the orchestrator role or auto-approve over HTTP, and the role is checked against the live run at each call
status: done
parent: S-0897
owner: alex
created: 2026-12-09T02:15:52Z
updated: 2026-12-09T03:28:57Z
transitions:
  - to: ready
    at: 2026-12-09T03:12:27Z
    by: agent-S-0897
  - to: in-progress
    at: 2026-12-09T03:12:27Z
    by: agent-S-0897
  - to: done
    at: 2026-12-09T03:28:57Z
    by: agent-S-0897
stream: S-0897
tags: [mcp, security, go]
touches: [flai/cmd/mcp_http.go, flai/cmd/mcp_http_test.go, flai/cmd/mcp_http_permission_test.go, flai/cmd/mcp.go, docs/users/flai-reference.md]
after: [T-3823, T-3825]
usage:
  source: log
  seconds: 990
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 116
      output: 39253
      cache_read: 8897031
      cache_write: 325734
      cost: 4.4451
---
# T-3824 Only a bound caller gets the orchestrator role or auto-approve over HTTP, and the role is checked against the live run at each call

## Work

Use the bound mark T-3823 passes to `NewServer`. It waits for T-3823 because it reads that mark.

- `flai/cmd/mcp_http.go`: `mcpHTTPRole` gives `guard.RoleOrchestrate`, and `mcpServedAgent` the served story agent's auto-approve, only to a bound caller whose name is flai serve's run.
- `flai/internal/mcpserver/server.go`: `orchestrator()` asks, at each call, whether the orchestrator's run is still live, in place of the role fixed when the pooled server was built, so `accept`, `resolve`, `queue_add`, and the other callers lose it once the run ends. `permission.go`'s `autoApproves` takes the same bound check.
- Reproduce I-0416 in a test first: the project token with `X-Flai-Agent: orchestrator`, while flai serve's orchestrator run is live, is today served `accept`.

## Done when

- `mcp_http_test.go` shows: the project token naming the orchestrator is refused `accept`, `resolve`, and `queue_add` while the run is live; the orchestrator's bound credential is served them; the same pooled server refuses them after the run ends.
- `mcp_http_permission_test.go` shows an unbound caller naming the served story agent is asked, not auto-approved.
- `flai test flai/cmd flai/internal/mcpserver` passes.

## Notes
