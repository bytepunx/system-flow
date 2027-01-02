---
id: T-5022
type: task
nature: remediation
title: Every Claude Code session flai starts is denied its file tools on the project's MCP token, and an ADR records how each harness is held
status: backlog
parent: S-1161
owner: alex
created: 2027-01-02T11:28:02Z
updated: 2027-01-02T11:28:02Z
transitions: []
stream: S-1161
tags: [cli]
touches: [design/adrs/README.md, flai/internal/harness/adapters.go, flai/internal/harness/harness_test.go]
---
# T-5022 Every Claude Code session flai starts is denied its file tools on the project's MCP token, and an ADR records how each harness is held

## Work

Waits for no task. The other two read its ADR.

- **Try the rule first.** In a scratch project under the session's scratch folder, with a made-up token in `.flai-cache/mcp.token`, run the installed Claude Code headless on a small model with `--disallowedTools "Read(//**/.flai-cache/mcp.token)"` and the adapter's default arguments. Have it use Read on the file, Grep with content output on the file and on `.flai-cache`, and Read from a sub-agent. Do it once from the project's root and once from a folder under `.flai-cache/worktrees`. Note the version and what each tool answered. Never use the real token.
- **Write the ADR**, refining ADR-0413 § 6 and § 7. It says that flai denies the file tools of every session it starts the project's token, by the harness's own permission rule on Claude Code and by `flai guard` on OpenCode, whose plugin hands the guard every call. It records what the trial showed, why no hook on Read, Grep, and Glob was added (a process for each read, and only in projects whose `.claude/settings.json` was upgraded), and what stays open: code an interpreter runs that reads the file.
- **Pass the rule.** In `flai/internal/harness/adapters.go`, have `Start` and `ClaudeCodeCheck` pass the rule in a `--disallowedTools` of its own, after `disallowedRoles` and ahead of `permissionArgs`, so that the operator's own arguments still come last. It goes to every session, whatever its role, a story's agent included. The pattern names the file in any project, so no path needs escaping.
- If the trial shows that Claude Code does not hold a tool to the rule, do not ship the rule alone: hook that tool in `.claude/settings.json` and its template copy, and say so in the ADR.

## Done when

- A test shows the rule in the arguments of a session of each built-in role, of a defined role, of the assistant's first and resumed turn, of a story's agent, and of the check of a new Claude Code. It fails without the change.
- Tests cover a start whose host arguments allow `Read` or carry a `--disallowedTools` of their own, both kept beside the rule, a start with a disabled role, and the `command` adapter, which is given no such flag.
- The ADR is accepted, is in the index, and names the Claude Code version the trial ran on and what Read, Grep, and the sub-agent answered.

## Notes
