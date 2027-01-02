---
id: T-5023
type: task
nature: remediation
title: flai guard refuses an OpenCode sub-agent's read and search of the project's MCP token file, as it refuses the shell line that reads it
status: backlog
parent: S-1161
owner: alex
created: 2027-01-02T11:28:12Z
updated: 2027-01-02T11:28:12Z
transitions: []
stream: S-1161
tags: [cli]
touches: [flai/internal/guard/call.go, flai/internal/guard/opencode.go, flai/internal/guard/opencode_test.go, flai/internal/guard/mcpbearer.go, flai/internal/guard/mcpbearer_test.go, flai/internal/guard/guard.go, flai/cmd/guard.go, flai/cmd/guard_test.go, docs/users/flai-reference.md]
after: [T-5022]
---
# T-5023 flai guard refuses an OpenCode sub-agent's read and search of the project's MCP token file, as it refuses the shell line that reads it

## Work

Waits for T-5022: its ADR decides this rule, which the refusal and the code cite, and its trial says whether Claude Code's own calls need the guard too.

- OpenCode's plugin already hands every tool call to `flai guard`, but the guard reads a `read`, `grep`, `glob`, or `list` call as one it holds no rule on. Give `Call` in `flai/internal/guard/call.go` a kind for a file read, with the path it reads or searches and the pattern of names it takes, and fill it in `openCodeCall` from `filePath`, `path`, `include`, and `glob`'s `pattern`.
- In `Guard.bearer`, refuse such a call when it names `.flai-cache/mcp.token`, in full, relative, with `..`, or through a link, or when it searches the contents of the `.flai-cache` folder itself. Resolve links as the guard does for a write. Hold the callers the shell rule holds: every sub-agent, and a session held to a role file. S-1002 is to hold a story's own agent to both, so leave that to it.
- Leave every other read alone, at no cost: a worktree under `.flai-cache/worktrees`, `.flai-cache/mcp.log`, a search of the project for the text `mcp.token`.
- Change the help of `flai guard` in `flai/cmd/guard.go` and the package comment in `guard.go`, which both say that a read with the harness's Read tool is not seen, and generate `docs/users/flai-reference.md` again.

## Done when

- A test hands the guard the plugin's input for a sub-agent's `read` of the token's file, and it is refused with exit 2 and a reason that says to call the flai tool. It fails without the change.
- Tests cover the path in full, relative, with `..`, and through a link, a `grep` of the file and of `.flai-cache`, a call with no path, a path that does not exist, and arguments that are not of their kind.
- Tests show that other reads and searches pass, the worktrees' among them, and that a story's own agent's calls are decided as before.
- `flai-reference.md` is current.

## Notes
