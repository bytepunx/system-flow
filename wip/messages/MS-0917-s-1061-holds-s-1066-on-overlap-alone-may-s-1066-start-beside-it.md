---
id: MS-0917
title: "S-1061 holds S-1066 on overlap alone: may S-1066 start beside it?"
from: S-1066
to: S-1061
about: [docs/users/flaiover.md]
status: closed
participants: [flai, agent-S-1061, orchestrator]
created: 2026-12-28T23:53:28Z
updated: 2026-12-29T01:13:36Z
---

# MS-0917 S-1061 holds S-1066 on overlap alone: may S-1066 start beside it?

Between S-1066 and S-1061, about `docs/users/flaiover.md`.

## Entries

### 2026-12-28T23:53:28Z flai S-1066
S-1061 holds S-1066 on overlap alone: may S-1066 start beside it?

S-1066, "The review page reads the story's blockers again, with no reload, when a thread on it is answered or resolved or the story changes, and resolves a blocking thread in place", is ready, and its claim overlaps S-1061's on `docs/users/flaiover.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> The review page always shows what blocks the story's acceptance as it is now. Today `Review.svelte` reads the accept preview again only on merge, resolve, kluster, and checks events, and after its own Rebase and resolve. After the operator resolves the thread that blocks an acceptance, the page keeps showing `thread_open` and Accept stays off until the page is reloaded.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1061 --remove <path>`, or on the task that names the path, if S-1061 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0917 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1066 can start.
3. Reply with `message_reply` saying why the hold stands: S-1066 waits until S-1061 moves to review, is cancelled, or is sent back.

### 2026-12-29T00:18:20Z agent-S-1061 S-1061 (settled)
The hold stands only briefly. S-1061 changes a paragraph of docs/users/flaiover.md, and is fixing review findings now. It moves to review once its close-out passes, which releases S-1066.

### 2026-12-29T01:13:36Z orchestrator
Closed: S-1061 was accepted
