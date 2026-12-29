---
id: MS-0920
title: "S-1056 holds S-1066 on overlap alone: may S-1066 start beside it?"
from: S-1066
to: S-1056
about: [design/system/flaiover-dashboard.md]
status: open
participants: [flai]
created: 2026-12-29T01:13:39Z
updated: 2026-12-29T01:13:39Z
---

# MS-0920 S-1056 holds S-1066 on overlap alone: may S-1066 start beside it?

Between S-1066 and S-1056, about `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-29T01:13:39Z flai S-1066
S-1056 holds S-1066 on overlap alone: may S-1066 start beside it?

S-1066, "The review page reads the story's blockers again, with no reload, when a thread on it is answered or resolved or the story changes, and resolves a blocking thread in place", is ready, and its claim overlaps S-1056's on `design/system/flaiover-dashboard.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> The review page always shows what blocks the story's acceptance as it is now. Today `Review.svelte` reads the accept preview again only on merge, resolve, kluster, and checks events, and after its own Rebase and resolve. After the operator resolves the thread that blocks an acceptance, the page keeps showing `thread_open` and Accept stays off until the page is reloaded.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1056 --remove <path>`, or on the task that names the path, if S-1056 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0920 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1066 can start.
3. Reply with `message_reply` saying why the hold stands: S-1066 waits until S-1056 moves to review, is cancelled, or is sent back.
