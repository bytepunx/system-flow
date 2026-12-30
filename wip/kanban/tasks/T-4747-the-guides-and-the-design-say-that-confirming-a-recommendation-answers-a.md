---
id: T-4747
type: task
nature: remediation
title: The guides and the design say that confirming a recommendation answers a permission thread
status: backlog
parent: S-1100
owner: alex
created: 2026-12-30T13:29:19Z
updated: 2026-12-30T13:29:19Z
transitions: []
stream: S-1100
tags: [cli]
touches: [docs/users/flai.md, design/system/strategic-agents.md, design/system/flai-cli.md]
after: [T-4746]
---
# T-4747 The guides and the design say that confirming a recommendation answers a permission thread

## Work

Waits for T-4746, whose behaviour it describes.

- In `docs/users/flai.md`, § Writes to protected paths and the `permission_prompt` row of the MCP tools, say in sentences of their own that confirming a recommendation to allow lets the write through, that confirming one to refuse refuses it, and that a confirmation of any other is no answer, so the thread stays open for a plain `allow`.
- In `design/system/strategic-agents.md`, § Answering threads (S-0220), say that a recommendation on a permission thread begins with `allow` or `refuse`, that flai refuses to write any other there, and that only the operator confirms it.
- In `design/system/flai-cli.md`, bring the `permission_prompt` text of the `flai mcp` row and the `ask/` and `threads/` lines of the package list into line, linking the ADR.

## Done when

- Each of the three documents says what T-4746 built, links the ADR, and has today's `updated`.
- No sentence left in them says that only a reply answers a permission thread.
- `flai check --strict` and the markdown lint pass.

## Notes
