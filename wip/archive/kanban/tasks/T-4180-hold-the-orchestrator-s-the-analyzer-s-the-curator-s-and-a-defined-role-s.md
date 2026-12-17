---
id: T-4180
type: task
nature: remediation
title: Hold the orchestrator's, the analyzer's, the curator's, and a defined role's starts for the HTTP MCP server
status: done
parent: S-0987
owner: alex
created: 2026-12-17T08:32:21Z
updated: 2026-12-17T09:10:23Z
transitions:
  - to: ready
    at: 2026-12-17T08:54:04Z
    by: system-flow
  - to: in-progress
    at: 2026-12-17T08:54:04Z
    by: system-flow
  - to: done
    at: 2026-12-17T09:10:23Z
    by: agent-S-0987
stream: S-0987
tags: [flai]
touches: [flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/analyze.go, flai/internal/serve/curate.go, flai/internal/serve/role.go]
after: [T-4176]
usage:
  source: log
  seconds: 979
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 184
      output: 8605
      cache_read: 1623590
      cache_write: 87928
      cost: 1.0253
---
# T-4180 Hold the orchestrator's, the analyzer's, the curator's, and a defined role's starts for the HTTP MCP server

## Work

Waits for T-4176, whose hold and wait type it uses. It runs beside the planner's task, which changes other files.

- In `flai/internal/serve/orchestrate.go`, `analyze.go`, `curate.go`, and `role.go`, each start already holds on `imageWait`. Match the held-start wait T-4176 adds in its place, so that a start in the seconds after a restart is made once the server is up and is not recorded failed.
- In `orchestrate.go`, where the orchestrator's last run is judged held (`run.imageHeld()` near its start), count a run held for the MCP server as held too, with words that name the server.
- Leave `assistant.go` as it is: the assistant's turn refuses at once.
- In `flai/internal/serve/orchestrate_test.go`, test that an orchestrator start made while the server's state file is absent is made once the state appears, with no failed run recorded. One test is enough, since the four starts share the hold.

## Done when

- The orchestrator's, the analyzer's, the curator's, and a defined role's starts hold on the MCP wait as they hold on an image wait.
- `flai test` on the files changed passes.

## Notes
