---
id: T-4060
type: task
nature: feature
title: "Start the assistant on its harness as role assist: the operator's message as its prompt, its session started or resumed, the HTTP MCP server with a per-run credential, and the guard holding it to its role file"
status: done
parent: S-0953
owner: alex
created: 2026-12-12T22:58:02Z
updated: 2026-12-13T00:09:28Z
transitions:
  - to: ready
    at: 2026-12-12T23:52:20Z
    by: agent-S-0953
  - to: in-progress
    at: 2026-12-12T23:52:20Z
    by: agent-S-0953
  - to: done
    at: 2026-12-13T00:09:28Z
    by: agent-S-0953
stream: S-0953
tags: []
touches: [flai/internal/conventions/conventions.go, flai/internal/harness/harness.go, flai/internal/harness/adapters.go, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/internal/harness/harness_test.go]
after: [T-4028]
usage:
  source: log
  seconds: 1028
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 325
      output: 35190
      cache_read: 6244875
      cache_write: 284180
      cost: 3.5293
---
# T-4060 Start the assistant on its harness as role assist: the operator's message as its prompt, its session started or resumed, the HTTP MCP server with a per-run credential, and the guard holding it to its role file

## Work

Implement ADR-0373 § 4 and § 5 in the harness and the guard, below the store and the turn. Add the role verb `assist` (`conventions.RoleAssist`) and let `harness.Request` start it: `roleEnv` gives `FLAI_ROLE=assist` and refuses a story, an item, a focus, or a since; `Prompt` returns the operator's message, a new `Request` field, word for word, and refuses an empty one; claude-code's `Start` names the assistant's definition with `--agent assistant` (`claudeCodeStrategic`) and starts the session flai names with `--session-id`, or resumes it with `--resume` when the request says so. On the host, an assistant request that names the MCP URL and token variables gets the HTTP MCP file under the request's cache, as a container start does, so that the turn reaches the HTTP server with its own credential; every other host start keeps stdio. Hold `FLAI_ROLE=assist` in `flai/internal/guard/roles.go` to its role file, as the curator is held. Waits for T-4028, whose baseline role file it loads and holds the turn to.

## Done when

Tests cover the assistant's environment and refusals, its prompt, a first turn's `--session-id` and a later turn's `--resume`, the HTTP MCP file on the host, and the guard allowing what the role file names and refusing an edit and a command it does not name; `flai test` passes on `flai/internal/harness`, `flai/internal/guard`, and `flai/internal/conventions`.

## Notes
