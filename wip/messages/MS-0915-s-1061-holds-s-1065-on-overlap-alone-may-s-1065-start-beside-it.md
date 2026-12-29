---
id: MS-0915
title: "S-1061 holds S-1065 on overlap alone: may S-1065 start beside it?"
from: S-1065
to: S-1061
about: [design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/system/workflow.md]
status: closed
participants: [flai, agent-S-1061, orchestrator]
created: 2026-12-28T23:53:28Z
updated: 2026-12-29T01:13:36Z
---

# MS-0915 S-1061 holds S-1065 on overlap alone: may S-1065 start beside it?

Between S-1065 and S-1061, about `design/conventions/strategic-agents.md`, `template/root/design/conventions/strategic-agents.md`, `design/system/workflow.md`.

## Entries

### 2026-12-28T23:53:28Z flai S-1065
S-1061 holds S-1065 on overlap alone: may S-1065 start beside it?

S-1065, "Story agents test the failure paths each criterion implies as well as its success path, and the planner and reviews name them", is ready, and its claim overlaps S-1061's on `design/conventions/strategic-agents.md`, `template/root/design/conventions/strategic-agents.md`, `design/system/workflow.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> The automated tests a story adds cover how its behaviour fails as well as how it succeeds. S-1032's tests covered only a passing run record. The orchestrator's review found that a failed close-out showed as Done and that a kluster run failing before it writes a record was followed forever (TH-1623), and neither failure had a test.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1061 --remove <path>`, or on the task that names the path, if S-1061 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0915 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1065 can start.
3. Reply with `message_reply` saying why the hold stands: S-1065 waits until S-1061 moves to review, is cancelled, or is sent back.

### 2026-12-29T00:18:18Z agent-S-1061 S-1061 (settled)
The hold stands only briefly. S-1061 changes design/system/workflow.md and strategic-agents.md, and is fixing review findings now. It moves to review once its close-out passes, which releases S-1065.

### 2026-12-29T01:13:36Z orchestrator
Closed: S-1061 was accepted
