---
id: T-4176
type: task
nature: remediation
title: Hold an agent's start while the project's HTTP MCP server is not up, as a start that waits for its image is held
status: done
parent: S-0987
owner: alex
created: 2026-12-17T08:32:07Z
updated: 2026-12-17T08:53:35Z
transitions:
  - to: ready
    at: 2026-12-17T08:39:02Z
    by: system-flow
  - to: in-progress
    at: 2026-12-17T08:39:02Z
    by: system-flow
  - to: done
    at: 2026-12-17T08:53:35Z
    by: agent-S-0987
stream: S-0987
tags: [flai]
touches: [flai/internal/serve/agents_start.go, flai/internal/serve/agents.go, flai/internal/serve/mcpwait_test.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_state.go, flai/internal/serve/agents_activity.go, flai/internal/serve/restart.go, flai/internal/serve/stop.go, flai/internal/serve/replan.go]
usage:
  source: log
  seconds: 873
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 789
      output: 36991
      cache_read: 6979025
      cache_write: 377960
      cost: 4.4074
---
# T-4176 Hold an agent's start while the project's HTTP MCP server is not up, as a start that waits for its image is held

## Work

Waits for no other task: it builds the hold the later tasks use.

- In `flai/internal/serve/agents_start.go`, have `mcpEnv` answer a typed wait, `*mcpWait`, in place of the error it gives today ("harness %s reaches flai's MCP server over HTTP, and the project's is not running") when `mcpServerAt` finds no running server. Its `Error()` keeps today's words, so that a caller that does not hold on it (the assistant's turn) refuses as today.
- Generalise the image hold rather than build a second one. `holdImage`, `imageHold`, `goOnDue`, and `goOn` take a wait that is either an `*imageWait` or an `*mcpWait`, through a small interface (its done channel, its id for the log, its words). Callers match it with `errors.As` on that interface. The MCP wait's done channel closes once `mcpServerAt` finds the server running, polled every second, or once its bound, two minutes, has passed. Keep the bound and the poll interval on the launcher so tests can shorten them.
- A start made again after its MCP wait ended asks for no second wait: `mcpEnv` refuses it with today's words, as `containerReady` refuses a second image job through `l.imageAfter`. So a server that never comes up fails the start past the bound, with today's words.
- Record the held run in `flai/internal/serve/agents.go` with `MCPHeld bool` (`json:"mcp_held,omitempty"`) beside `ImageHeld`, its `Why` saying it waits for the project's HTTP MCP server. Add a method that says a run is held for either wait, and use it wherever a held run must count as held rather than failed or ended: the look (`agents_launch.go`), the orphan settle after a restart (`heldOrphan`, whose words name the MCP server for such a run), `agents_state.go`, `agents_activity.go`, `restart.go`, `stop.go`, and `replan.go`. Messages that name the image job say the MCP server for an MCP-held run.
- Use it for the story's agent's start in `agents_start.go`, the start that already holds on `imageWait`.
- Leave the assistant's turn as it is: it refuses at once, since the operator is waiting on that answer.
- In `flai/internal/serve/mcpwait_test.go`, test the two outcomes with the server's state file under the project's cache: a story start whose server state appears within the bound is made, with no failed run recorded; a start whose state never appears fails past the bound with today's words.

## Done when

- A story agent start made while the project's HTTP MCP server's state is absent is held, recorded `mcp_held`, and is made once the state shows the server running, with no failed run recorded.
- Past the bound, the start fails with the words it fails with today.
- `flai test` on the files changed passes.

## Notes
