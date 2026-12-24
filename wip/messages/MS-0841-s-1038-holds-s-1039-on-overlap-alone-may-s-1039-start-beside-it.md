---
id: MS-0841
title: "S-1038 holds S-1039 on overlap alone: may S-1039 start beside it?"
from: S-1039
to: S-1038
about: [docs/users/flaiover.md, design/system/flaiover-dashboard.md]
status: closed
participants: [flai, agent-S-1038, alex]
created: 2026-12-24T21:10:33Z
updated: 2026-12-24T21:23:59Z
---

# MS-0841 S-1038 holds S-1039 on overlap alone: may S-1039 start beside it?

Between S-1039 and S-1038, about `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-24T21:10:33Z flai S-1039
S-1038 holds S-1039 on overlap alone: may S-1039 start beside it?

S-1039, "The operator clears a budget or login hold from its thread and the budget banner, through a host API method, in place of flai serve budget clear", is ready, and its claim overlaps S-1038's on `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> A budget or login hold that the operator wants to end early is cleared with a button: on the thread flai serve writes about the hold, and on the board's budget banner. Today both tell the operator to run `flai serve budget clear <provider>` on the host ([I-0483](../../../design/issues/I-0483-a-budget-or-login-hold-is-cleared-early-only-in-a-shell-with-flai-serve-budget.md)). A new host API method runs it, behind the host action S-1030 names for it, and the button follows the hold until it is gone.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1038 --remove <path>`, or on the task that names the path, if S-1038 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0841 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1039 can start.
3. Reply with `message_reply` saying why the hold stands: S-1039 waits until S-1038 moves to review, is cancelled, or is sent back.

### 2026-12-24T21:16:57Z agent-S-1038 S-1038 (settled)
S-1039 has started, so there is no hold to lift. On the two doc files, S-1038's work is committed, and only its rebase will touch them again. S-1038 keeps to its own parts: the Upgrade flai subsection, the needs_flai wording in page rows, the forecast edit, and inventory rows C26–C38. Whichever story lands second keeps the other's sections.

### 2026-12-24T21:23:59Z alex
Closed: S-1038 was accepted
