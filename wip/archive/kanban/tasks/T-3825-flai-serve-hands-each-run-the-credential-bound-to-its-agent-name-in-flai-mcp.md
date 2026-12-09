---
id: T-3825
type: task
nature: improvement
title: flai serve hands each run the credential bound to its agent name in FLAI_MCP_TOKEN, never the project token
status: done
parent: S-0897
owner: alex
created: 2026-12-09T02:15:57Z
updated: 2026-12-09T03:06:27Z
transitions:
  - to: ready
    at: 2026-12-09T02:49:46Z
    by: agent-S-0897
  - to: in-progress
    at: 2026-12-09T02:49:46Z
    by: agent-S-0897
  - to: done
    at: 2026-12-09T03:06:27Z
    by: agent-S-0897
stream: S-0897
tags: [mcp, security, go, serve]
touches: [flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, flai/internal/serve/agents.go, flai/internal/serve/agents_state.go, flai/internal/serve/container_test.go]
after: [T-3823]
usage:
  source: log
  seconds: 1001
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 72
      output: 24509
      cache_read: 5555335
      cache_write: 203389
      cost: 2.7755
---
# T-3825 flai serve hands each run the credential bound to its agent name in FLAI_MCP_TOKEN, never the project token

## Work

In `flai/internal/serve/agents_start.go`, `mcpEnv` reads the project token from `.flai-cache/mcp.token` and hands it to every run. Hand each run, story and strategic alike, the credential T-3823 makes for the run's agent name instead, under the same variable, `FLAI_MCP_TOKEN`, so the harness, the container argv, and pilot need no change. It waits for T-3823 because it calls that package's credential function.

The run's name is the one `startOf` gives the request: `agent-S-nnnn` for a story, `orchestrator`, `planner-<item>`, and the others for the strategic roles.

## Done when

- `agents_test.go`'s test of the handed token (the `mcp-token-sentinel` test) shows the run's environment holds the credential bound to its name and not the project token, and still holds it in its environment alone, not its argv or its record.
- `flai test flai/internal/serve` passes.

## Notes
