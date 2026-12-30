---
id: T-4665
type: task
nature: improvement
title: The MCP server asks a judge before each tool call, and the guard reads a flai tool's raw arguments for it
status: done
parent: S-1086
owner: alex
created: 2026-12-30T06:01:14Z
updated: 2026-12-30T06:29:27Z
transitions:
  - to: ready
    at: 2026-12-30T06:16:28Z
    by: system-flow
  - to: in-progress
    at: 2026-12-30T06:16:28Z
    by: system-flow
  - to: done
    at: 2026-12-30T06:29:27Z
    by: agent-S-1086
stream: S-1086
tags: [flai]
touches: [flai/internal/mcpserver/gate.go, flai/internal/mcpserver/gate_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/orchestrate.go, flai/internal/guard/claudecode.go, flai/internal/guard/claudecode_test.go]
after: [T-4663]
usage:
  source: log
  seconds: 779
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 132
      output: 4725
      cache_read: 635678
      cache_write: 28162
      cost: 0.4475
---
# T-4665 The MCP server asks a judge before each tool call, and the guard reads a flai tool's raw arguments for it

## Work

Waits for T-4663, which decides the gate and what passes it.

- In `flai/internal/mcpserver`, add an option that judges a call: given the tool's name and its raw arguments, it answers why the call is refused, or nothing. Run it as receiving middleware beside `followFlow` in `New`, before the tool runs. A refusal is a tool error, as `flowRefused` makes one, so that the agent reads the reason. With no judge set, as over stdio, every call goes on as today.
- Let `permission_prompt` through unjudged: the harness calls it, and no role file lists it.
- In `flai/internal/guard`, take the reading of a flai tool's arguments out of `Input.UnmarshalJSON` into a function that makes `Args` from raw JSON, `Fields` and `CostOfDelay` among them, and have both the hook and the server use it.
- Rewrite the comment on the assistant's branch of `releasePublish` (`orchestrate.go`), which says that only the guard knows what the operator allowed: the judge now stands in front of it.

## Done when

- Tests show a refused call answered as a tool error with the judge's reason, its tool never run and nothing written, and an allowed one answered as before.
- Tests cover a judge that fails, which refuses a write; arguments that are not an object; `permission_prompt` with a judge that refuses everything; and a request that is no tool call.
- A test holds the hook's `Args` and the server's to the same value for the same input, with a `draft` false given, a `draft` left out, and a `cost_of_delay` that is not an object.
- `flai test` passes on the changed paths.

## Notes

The folder server (`folder.go`) serves no run's credential, so it takes no judge unless T-4663 says otherwise.
