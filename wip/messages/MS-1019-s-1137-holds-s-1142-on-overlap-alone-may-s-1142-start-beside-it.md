---
id: MS-1019
title: "S-1137 holds S-1142 on overlap alone: may S-1142 start beside it?"
from: S-1142
to: S-1137
about: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/internal/threads/decide.go, design/system/strategic-agents.md, flai/internal/threads/decide_test.go, flai/cmd/thread_decide.go, flai/cmd/thread_decide_test.go, flai/internal/mcpserver/thread_decide.go, flai/internal/mcpserver/thread_decide_test.go, flai/internal/roles/baseline_test.go]
status: open
participants: [flai]
created: 2027-01-01T16:15:02Z
updated: 2027-01-01T16:15:02Z
---

# MS-1019 S-1137 holds S-1142 on overlap alone: may S-1142 start beside it?

Between S-1142 and S-1137, about `flai/internal/roles/baseline/delegate.md`, `template/root/design/workflows/roles/delegate.md`, `design/workflows/roles/delegate.md`, `flai/internal/threads/decide.go`, `design/system/strategic-agents.md`, `flai/internal/threads/decide_test.go`, `flai/cmd/thread_decide.go`, `flai/cmd/thread_decide_test.go`, `flai/internal/mcpserver/thread_decide.go`, `flai/internal/mcpserver/thread_decide_test.go`, `flai/internal/roles/baseline_test.go`.

## Entries

### 2027-01-01T16:15:02Z flai S-1142
S-1137 holds S-1142 on overlap alone: may S-1142 start beside it?

S-1142, "A convention says how a decision is summed up for the operator, and flai refuses a summary that breaks it", is ready, and its claim overlaps S-1137's on `flai/internal/roles/baseline/delegate.md`, `template/root/design/workflows/roles/delegate.md`, `design/workflows/roles/delegate.md`, `flai/internal/threads/decide.go`, `design/system/strategic-agents.md`, `flai/internal/threads/decide_test.go`, `flai/cmd/thread_decide.go`, `flai/cmd/thread_decide_test.go`, `flai/internal/mcpserver/thread_decide.go`, `flai/internal/mcpserver/thread_decide_test.go`, `flai/internal/roles/baseline_test.go`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> Make each line of the ledger readable on its own, by an operator who has not seen the thread.
>
> flai can hold a summary to what can be counted: a verdict in a field of its own, its length, and its IDs. The refusal comes when the text is written, while the agent that wrote it can still shorten it.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1137 --remove <path>`, or on the task that names the path, if S-1137 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-1019 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1142 can start.
3. Reply with `message_reply` saying why the hold stands: S-1142 waits until S-1137 moves to review, is cancelled, or is sent back.
