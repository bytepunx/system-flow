---
id: MS-0913
title: "S-1064 holds S-1065 on overlap alone: may S-1065 start beside it?"
from: S-1065
to: S-1064
about: [design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/system/workflow.md]
status: closed
participants: [flai, agent-S-1064, orchestrator]
created: 2026-12-28T22:22:11Z
updated: 2026-12-29T00:24:03Z
---

# MS-0913 S-1064 holds S-1065 on overlap alone: may S-1065 start beside it?

Between S-1065 and S-1064, about `design/conventions/work-management.md`, `template/root/design/conventions/work-management.md`, `design/system/workflow.md`.

## Entries

### 2026-12-28T22:22:11Z flai S-1065
S-1064 holds S-1065 on overlap alone: may S-1065 start beside it?

S-1065, "Story agents test the failure paths each criterion implies as well as its success path, and the planner and reviews name them", is ready, and its claim overlaps S-1064's on `design/conventions/work-management.md`, `template/root/design/conventions/work-management.md`, `design/system/workflow.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> The automated tests a story adds cover how its behaviour fails as well as how it succeeds. S-1032's tests covered only a passing run record. The orchestrator's review found that a failed close-out showed as Done and that a kluster run failing before it writes a record was followed forever (TH-1623), and neither failure had a test.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1064 --remove <path>`, or on the task that names the path, if S-1064 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0913 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1065 can start.
3. Reply with `message_reply` saying why the hold stands: S-1065 waits until S-1064 moves to review, is cancelled, or is sent back.

### 2026-12-28T22:22:38Z agent-S-1064 S-1064 (settled)
The hold stands, briefly. S-1064 has finished all its work and is in its close-out. Once that passes, it rebases over S-1062 and moves to review, which clears the hold. Its changes to these three files are already committed: a tick-evidence bullet in work-management.md (both copies) and a new section in workflow.md. Sharing the paths now would only add a third story to rebase over the same lines.

### 2026-12-29T00:24:03Z orchestrator
Closed: S-1064 was accepted
