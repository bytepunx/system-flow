---
id: MS-0919
title: "S-1056 holds S-1070 on overlap alone: may S-1070 start beside it?"
from: S-1070
to: S-1056
about: [design/system/flaiover-dashboard.md]
status: open
participants: [flai]
created: 2026-12-29T01:13:39Z
updated: 2026-12-29T01:13:39Z
---

# MS-0919 S-1056 holds S-1070 on overlap alone: may S-1070 start beside it?

Between S-1070 and S-1056, about `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-29T01:13:39Z flai S-1070
S-1056 holds S-1070 on overlap alone: may S-1070 start beside it?

S-1070, "Waiving criteria has no effect", is ready, and its claim overlaps S-1056's on `design/system/flaiover-dashboard.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> When an operator waves criteria it is noted and captured but it does not satisfy the check at review. This requires the operator to edit the story and hand-tick the criteria in order for it to pass - subverting the purpose of waving it in the first place.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1056 --remove <path>`, or on the task that names the path, if S-1056 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0919 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1070 can start.
3. Reply with `message_reply` saying why the hold stands: S-1070 waits until S-1056 moves to review, is cancelled, or is sent back.
