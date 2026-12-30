---
id: T-4666
type: task
nature: improvement
title: flai guard refuses a role's and a sub-agent's shell line that takes the MCP server's bearer
status: done
parent: S-1086
owner: alex
created: 2026-12-30T06:01:21Z
updated: 2026-12-30T06:39:34Z
transitions:
  - to: ready
    at: 2026-12-30T06:16:28Z
    by: system-flow
  - to: in-progress
    at: 2026-12-30T06:16:29Z
    by: system-flow
  - to: done
    at: 2026-12-30T06:39:34Z
    by: system-flow
stream: S-1086
tags: [flai]
touches: [flai/internal/guard/mcpbearer.go, flai/internal/guard/mcpbearer_test.go, flai/internal/guard/call.go, flai/internal/guard/guard.go, flai/cmd/guard.go, docs/users/flai-reference.md]
after: [T-4663]
usage:
  source: log
  seconds: 1385
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 907
      output: 32368
      cache_read: 4354959
      cache_write: 192936
      cost: 3.0655
---
# T-4666 flai guard refuses a role's and a sub-agent's shell line that takes the MCP server's bearer

## Work

Waits for T-4663, which decides what the guard refuses here and what it cannot see.

The server's gate holds a run's own bearer. It cannot hold two callers: a sub-agent, which presents its session's bearer, and a role's shell that reads the project's token from `.flai-cache/mcp.token` and is served unbound. The guard refuses both the shell line that gets there.

- For a sub-agent, and for a session held to a role file, refuse a shell line that expands `FLAI_MCP_TOKEN`, prints it by name with `printenv`, or names the project's `.flai-cache/mcp.token` as a file a command reads. Judge it in `Decide`, before a role's own rules, so that no role file grants it.
- Pass a line that only searches for either name as text, such as `grep -rn FLAI_MCP_TOKEN flai`: explorers and planners search this repository for both.
- Word the refusal with what to do instead: call the tool through the harness, or ask on a thread.
- Say the rule in the package comment and in `flai guard --help`, and write `docs/users/flai-reference.md` again with `make flai-reference`.

## Done when

- Tests refuse each form, in quotes, in a `bash -c` script, and in a heredoc a shell reads, for a sub-agent, a planner, the assistant with every permission on, and a defined role.
- Tests pass the same names searched for as text, a story's agent's own line, and the operator's own session.
- The help names what the rule does not see, as the ADR records it.
- `flai test` passes on the changed paths, `TestReferenceIsCurrent` among them.

## Notes

`flai mcp` and `flai mcp token` are refused to a role and a sub-agent already: neither is among the guard's reads or in a role file. Hold that with a test here. S-1087 changes how the guard reads interpreters, in the same package; whichever lands second takes the other's change at its sync.
