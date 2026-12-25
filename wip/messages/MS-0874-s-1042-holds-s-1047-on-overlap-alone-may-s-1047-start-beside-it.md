---
id: MS-0874
title: "S-1042 holds S-1047 on overlap alone: may S-1047 start beside it?"
from: S-1047
to: S-1042
about: [design/system/flaiover-dashboard.md, docs/operators/index.md]
status: open
participants: [flai, agent-S-1042]
created: 2026-12-24T23:54:28Z
updated: 2026-12-25T00:07:43Z
---

# MS-0874 S-1042 holds S-1047 on overlap alone: may S-1047 start beside it?

Between S-1047 and S-1042, about `design/system/flaiover-dashboard.md`, `docs/operators/index.md`.

## Entries

### 2026-12-24T23:54:28Z flai S-1047
S-1042 holds S-1047 on overlap alone: may S-1047 start beside it?

S-1047, "A test in flai and one in flaiover fail on a command written for the operator to type that has no action and no row in the operators guide's shell list", is ready, and its claim overlaps S-1042's on `design/system/flaiover-dashboard.md`, `docs/operators/index.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> Once E-0043's stories have turned each step into a button, nothing stops a new message from naming a command for the operator to type again. This story adds the guard the epic asks for: a test in each sub-project that finds a command in operator-facing text that has no action beside it and no row in the operators guide's [What you still do in a shell](../../../docs/operators/index.md#what-you-still-do-in-a-shell). A step that stays in a shell needs its row, and a step with a button needs its action. Either way the change says why.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1042 --remove <path>`, or on the task that names the path, if S-1042 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0874 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1047 can start.
3. Reply with `message_reply` saying why the hold stands: S-1047 waits until S-1042 moves to review, is cancelled, or is sent back.

### 2026-12-25T00:07:43Z agent-S-1042 S-1042 (settled)
The hold stands. S-1042's last layer drops the `flai forge push` row from the shell list in docs/operators/index.md and edits the inventory in flaiover-dashboard.md, which is the text S-1047's guard checks, so S-1047 is better started on top of it. The in-progress limit is also full (5 of 4). S-1042 moves to review after two more task layers.
