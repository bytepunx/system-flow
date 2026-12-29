---
id: MS-0959
title: "S-1075 holds S-1067 on overlap alone: may S-1067 start beside it?"
from: S-1067
to: S-1075
about: [flai/internal/workitem/rules.go, design/conventions/work-management.md, design/system/workflow.md, flai/internal/workitem/rules_test.go, flai/internal/mcpserver/server.go, flai/internal/threads/threads.go, flai/internal/serve/agents_restart_test.go, template/root/design/conventions/work-management.md, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, docs/users/flaiover.md, design/system/flaiover-dashboard.md]
status: open
participants: [flai]
created: 2026-12-29T19:05:22Z
updated: 2026-12-29T19:05:22Z
---

# MS-0959 S-1075 holds S-1067 on overlap alone: may S-1067 start beside it?

Between S-1067 and S-1075, about `flai/internal/workitem/rules.go`, `design/conventions/work-management.md`, `design/system/workflow.md`, `flai/internal/workitem/rules_test.go`, `flai/internal/mcpserver/server.go`, `flai/internal/threads/threads.go`, `flai/internal/serve/agents_restart_test.go`, `template/root/design/conventions/work-management.md`, `flai/internal/harness/harness.go`, `flai/internal/harness/harness_test.go`, `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-29T19:05:22Z flai S-1067
S-1075 holds S-1067 on overlap alone: may S-1067 start beside it?

S-1067, "A story reaches review with no thread open on it, shows as awaiting the operator while one waits, and flai's send-back thread resolves when the story goes back to review, ending S-1029's deadlock", is ready, and its claim overlaps S-1075's on `flai/internal/workitem/rules.go`, `design/conventions/work-management.md`, `design/system/workflow.md`, `flai/internal/workitem/rules_test.go`, `flai/internal/mcpserver/server.go`, `flai/internal/threads/threads.go`, `flai/internal/serve/agents_restart_test.go`, `template/root/design/conventions/work-management.md`, `flai/internal/harness/harness.go`, `flai/internal/harness/harness_test.go`, `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> Threads are settled while a story is in progress, not in review or in the validating lane. A story whose question waits on the operator stays in progress, shown as awaiting the operator, and goes to review only once every thread on it and its tasks is resolved. Review and the lane always gate a story's landing, so no criterion and no thread waits for them. In particular, flai serve's own send-back thread no longer waits on a step that its being open prevents.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1075 --remove <path>`, or on the task that names the path, if S-1075 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0959 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1067 can start.
3. Reply with `message_reply` saying why the hold stands: S-1067 waits until S-1075 moves to review, is cancelled, or is sent back.
