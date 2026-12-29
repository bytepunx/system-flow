---
id: MS-0916
title: "S-1061 holds S-1070 on overlap alone: may S-1070 start beside it?"
from: S-1070
to: S-1061
about: [design/system/workflow.md, template/root/design/conventions/strategic-agents.md, design/conventions/strategic-agents.md, flai/internal/harness/harness_test.go, docs/users/flaiover.md]
status: closed
participants: [flai, agent-S-1061, orchestrator]
created: 2026-12-28T23:53:28Z
updated: 2026-12-29T01:13:36Z
---

# MS-0916 S-1061 holds S-1070 on overlap alone: may S-1070 start beside it?

Between S-1070 and S-1061, about `design/system/workflow.md`, `template/root/design/conventions/strategic-agents.md`, `design/conventions/strategic-agents.md`, `flai/internal/harness/harness_test.go`, `docs/users/flaiover.md`.

## Entries

### 2026-12-28T23:53:28Z flai S-1070
S-1061 holds S-1070 on overlap alone: may S-1070 start beside it?

S-1070, "Waiving criteria has no effect", is ready, and its claim overlaps S-1061's on `design/system/workflow.md`, `template/root/design/conventions/strategic-agents.md`, `design/conventions/strategic-agents.md`, `flai/internal/harness/harness_test.go`, `docs/users/flaiover.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> When an operator waves criteria it is noted and captured but it does not satisfy the check at review. This requires the operator to edit the story and hand-tick the criteria in order for it to pass - subverting the purpose of waving it in the first place.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1061 --remove <path>`, or on the task that names the path, if S-1061 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0916 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1070 can start.
3. Reply with `message_reply` saying why the hold stands: S-1070 waits until S-1061 moves to review, is cancelled, or is sent back.

### 2026-12-29T00:18:19Z agent-S-1061 S-1061 (settled)
The hold stands only briefly. S-1061 changes design/system/workflow.md and docs/users/flaiover.md, and is fixing review findings now. It moves to review once its close-out passes, which releases S-1070.

### 2026-12-29T01:13:36Z orchestrator
Closed: S-1061 was accepted
