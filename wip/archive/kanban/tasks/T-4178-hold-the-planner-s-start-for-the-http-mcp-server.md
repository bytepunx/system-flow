---
id: T-4178
type: task
nature: remediation
title: Hold the planner's start for the HTTP MCP server
status: done
parent: S-0987
owner: alex
created: 2026-12-17T08:32:15Z
updated: 2026-12-17T09:10:07Z
transitions:
  - to: ready
    at: 2026-12-17T08:54:03Z
    by: system-flow
  - to: in-progress
    at: 2026-12-17T08:54:03Z
    by: system-flow
  - to: done
    at: 2026-12-17T09:10:07Z
    by: agent-S-0987
stream: S-0987
tags: [flai]
touches: [flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/internal/serve/plancandidates.go, flai/internal/serve/plancandidates_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/container.go]
after: [T-4176]
usage:
  source: log
  seconds: 964
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 332
      output: 15583
      cache_read: 2940127
      cache_write: 159227
      cost: 1.8567
---
# T-4178 Hold the planner's start for the HTTP MCP server

## Work

Waits for T-4176, whose hold and wait type it uses.

- In `flai/internal/serve/plan.go`, in `launcher.plan`, match the held-start wait in place of `*imageWait` alone, so that a planner start made while the project's HTTP MCP server is not up is held and made again once it is, with nothing recorded failed meanwhile.
- In `flai/internal/serve/plancandidates.go`, have `planHeld` keep a run held for the server back as it keeps one held for its image. Keep `planRetry` as it is for every failed run: past the hold's two-minute bound the server is broken, not restarting, and the hour's retry stands (S-0987's Decisions).
- In `flai/internal/serve/plan_test.go`, reproduce I-0476. Start the planner for a story with an adapter that asks for the HTTP server (`MCPAsker`) while the server's state file is absent, as in the seconds after an auto-upgrade restart. Write the state, and check that the planner is started, with no failed run and no failed `serve.plan` journal entry.
- In `flai/internal/serve/plancandidates_test.go`, check that an item whose planner run is held for the server is kept back with its reason.

## Done when

- The test reproducing I-0476 fails on main and passes with the change.
- `flai test` on the files changed passes.

## Notes
