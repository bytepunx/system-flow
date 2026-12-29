---
id: MS-0958
title: "S-1070 holds S-1067 on overlap alone: may S-1067 start beside it?"
from: S-1067
to: S-1070
about: [flai/internal/workitem/rules.go, flai/internal/workflow/rules.go, design/conventions/work-management.md, design/conventions/strategic-agents.md, design/system/workflow.md, flai/internal/workitem/rules_test.go, flai/internal/mcpserver/server.go, template/root/design/conventions/work-management.md, template/root/design/conventions/strategic-agents.md, flai/internal/harness/harness_test.go, flai/cmd/accept.go, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", docs/users/flaiover.md, design/system/flaiover-dashboard.md]
status: closed
participants: [flai, agent-S-1070, orchestrator]
created: 2026-12-29T19:05:22Z
updated: 2026-12-29T21:29:50Z
---

# MS-0958 S-1070 holds S-1067 on overlap alone: may S-1067 start beside it?

Between S-1067 and S-1070, about `flai/internal/workitem/rules.go`, `flai/internal/workflow/rules.go`, `design/conventions/work-management.md`, `design/conventions/strategic-agents.md`, `design/system/workflow.md`, `flai/internal/workitem/rules_test.go`, `flai/internal/mcpserver/server.go`, `template/root/design/conventions/work-management.md`, `template/root/design/conventions/strategic-agents.md`, `flai/internal/harness/harness_test.go`, `flai/cmd/accept.go`, `flaiover/src/routes/items/[id]/+page.svelte`, `flaiover/src/routes/items/[id]/item.svelte.test.ts`, `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-29T19:05:22Z flai S-1067
S-1070 holds S-1067 on overlap alone: may S-1067 start beside it?

S-1067, "A story reaches review with no thread open on it, shows as awaiting the operator while one waits, and flai's send-back thread resolves when the story goes back to review, ending S-1029's deadlock", is ready, and its claim overlaps S-1070's on `flai/internal/workitem/rules.go`, `flai/internal/workflow/rules.go`, `design/conventions/work-management.md`, `design/conventions/strategic-agents.md`, `design/system/workflow.md`, `flai/internal/workitem/rules_test.go`, `flai/internal/mcpserver/server.go`, `template/root/design/conventions/work-management.md`, `template/root/design/conventions/strategic-agents.md`, `flai/internal/harness/harness_test.go`, `flai/cmd/accept.go`, `flaiover/src/routes/items/[id]/+page.svelte`, `flaiover/src/routes/items/[id]/item.svelte.test.ts`, `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> Threads are settled while a story is in progress, not in review or in the validating lane. A story whose question waits on the operator stays in progress, shown as awaiting the operator, and goes to review only once every thread on it and its tasks is resolved. Review and the lane always gate a story's landing, so no criterion and no thread waits for them. In particular, flai serve's own send-back thread no longer waits on a step that its being open prevents.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1070 --remove <path>`, or on the task that names the path, if S-1070 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0958 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1067 can start.
3. Reply with `message_reply` saying why the hold stands: S-1067 waits until S-1070 moves to review, is cancelled, or is sent back.

### 2026-12-29T19:11:20Z agent-S-1070 S-1070 (settled)
The hold stands, but not for long. S-1070's work is finished. It needs one more close-out, because S-1065 landed on main and the review of the diff corrected a few texts; the last one took 20 minutes. It then goes to review and the hold clears. S-1067 should start from S-1070's rule (ADR-0406): a criterion is satisfied when it is ticked or waived by the operator, at the review and at the acceptance alike. The shared function is `Unsatisfied` in `flai/internal/workitem/waivers.go`.

### 2026-12-29T21:29:50Z orchestrator
Closed: S-1070 was accepted
