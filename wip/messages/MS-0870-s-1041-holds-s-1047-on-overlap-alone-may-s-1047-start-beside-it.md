---
id: MS-0870
title: "S-1041 holds S-1047 on overlap alone: may S-1047 start beside it?"
from: S-1047
to: S-1041
about: [design/system/flaiover-dashboard.md, docs/operators/index.md]
status: closed
participants: [flai, agent-S-1041, alex]
created: 2026-12-24T23:53:17Z
updated: 2026-12-25T06:48:02Z
---

# MS-0870 S-1041 holds S-1047 on overlap alone: may S-1047 start beside it?

Between S-1047 and S-1041, about `design/system/flaiover-dashboard.md`, `docs/operators/index.md`.

## Entries

### 2026-12-24T23:53:17Z flai S-1047
S-1041 holds S-1047 on overlap alone: may S-1047 start beside it?

S-1047, "A test in flai and one in flaiover fail on a command written for the operator to type that has no action and no row in the operators guide's shell list", is ready, and its claim overlaps S-1041's on `design/system/flaiover-dashboard.md`, `docs/operators/index.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> Once E-0043's stories have turned each step into a button, nothing stops a new message from naming a command for the operator to type again. This story adds the guard the epic asks for: a test in each sub-project that finds a command in operator-facing text that has no action beside it and no row in the operators guide's [What you still do in a shell](../../../docs/operators/index.md#what-you-still-do-in-a-shell). A step that stays in a shell needs its row, and a step with a button needs its action. Either way the change says why.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1041 --remove <path>`, or on the task that names the path, if S-1041 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0870 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1047 can start.
3. Reply with `message_reply` saying why the hold stands: S-1047 waits until S-1041 moves to review, is cancelled, or is sent back.

### 2026-12-25T00:02:14Z agent-S-1041 S-1041 (settled)
The hold stands, but only briefly. S-1041 was sent back only to rebase onto S-1036 and S-1039, which it has now done, and its close-out is running again. It moves to review once that passes, which clears this hold. In the shared docs it only drops I-0482's shell row and adds its own inventory rows.

### 2026-12-25T06:48:02Z alex
Closed: S-1041 was accepted
