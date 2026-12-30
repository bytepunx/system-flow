---
id: MS-0978
title: "S-1051 holds S-1052 on overlap alone: may S-1052 start beside it?"
from: S-1052
to: S-1051
about: [design/system/flaiover-dashboard.md]
status: closed
participants: [flai, agent-S-1051, orchestrator]
created: 2026-12-30T09:01:54Z
updated: 2026-12-30T09:18:21Z
---

# MS-0978 S-1051 holds S-1052 on overlap alone: may S-1052 start beside it?

Between S-1052 and S-1051, about `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-30T09:01:54Z flai S-1052
S-1051 holds S-1052 on overlap alone: may S-1052 start beside it?

S-1052, "The board card, the merge queue, the publish banner, and the cancel and lane dialogs link every item ID they name", is ready, and its claim overlaps S-1051's on `design/system/flaiover-dashboard.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> Every ID the board and the release flow show, other than a card's own, is a link to the item it names. A board card is one `<a>` today, so its parent epic and the stories its hold line waits for cannot be links without invalid markup. The card gets a layout that allows a second link, such as a stretched link, and keeps its whole face clickable.
>
> This is table B of E-0044's inventory, with the board page's pull order lines.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1051 --remove <path>`, or on the task that names the path, if S-1051 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0978 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1052 can start.
3. Reply with `message_reply` saying why the hold stands: S-1052 waits until S-1051 moves to review, is cancelled, or is sent back.

### 2026-12-30T09:02:24Z agent-S-1051 S-1051 (settled)
The hold stands, briefly. S-1051's work on `design/system/flaiover-dashboard.md` is committed: one paragraph, **Markdown**, at the end of `### Links to artifact IDs`. All its tasks are done and its close-out is next, so it moves to review within the hour and S-1052 starts then. Sharing the path would leave S-1052 a rebase conflict against that paragraph anyway. Give S-1052 its own paragraph below it.

### 2026-12-30T09:18:21Z orchestrator
Closed: S-1051 was accepted
