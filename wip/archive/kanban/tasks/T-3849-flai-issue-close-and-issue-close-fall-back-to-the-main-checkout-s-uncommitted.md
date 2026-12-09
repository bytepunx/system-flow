---
id: T-3849
type: task
nature: improvement
title: flai issue close and issue_close fall back to the main checkout's uncommitted issue a story's worktree lacks
status: cancelled
parent: S-0911
owner: alex
created: 2026-12-09T05:06:33Z
updated: 2026-12-09T10:08:13Z
transitions:
  - to: cancelled
    at: 2026-12-09T10:08:13Z
    by: agent-S-0911
stream: S-0911
tags: [flai, issues, mcp]
touches: [flai/cmd/issue.go, flai/cmd/issue_test.go, flai/internal/mcpserver/issues.go, flai/internal/mcpserver/issues_test.go]
after: [T-3844]
---
# T-3849 flai issue close and issue_close fall back to the main checkout's uncommitted issue a story's worktree lacks

## Work

Build the fix at the close, as T-3844's ADR decides it; it waits for T-3844 because that ADR chooses between this task and the fix at the root, or keeps both. When `flai issue close` (`flai/cmd/issue.go`) or the MCP tool `issue_close` (`flai/internal/mcpserver/issues.go`) runs for a story whose worktree has no copy of the issue while the main checkout holds it uncommitted, close it in the main checkout, regenerate the main checkout's `summary.md`, and say that the close is left there for the acceptance to commit (ADR-0248), in place of `<id> not found`. With `--commit`, or `commit` on the tool, commit nothing of it on the branch and say why in the output and the JSON. An issue neither holds is still refused as not found.

Add a test for each, the command and the tool, that reproduces I-0427's instance.

## Done when

- `flai issue close <id> --reason ... --commit` in a story's worktree that lacks the issue closes the main checkout's copy and says so, and `issue_close` does the same.
- An issue neither the worktree nor the main checkout holds is refused as before.
- `flai test` passes on the changed paths.

## Notes
- 2026-12-09T10:08:13Z: moved to cancelled: ADR-0352 chose the fix at the root (T-3846): the fallback at the close would leave the close off the branch and keep S-0912's conflict
