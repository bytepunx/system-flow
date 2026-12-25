---
id: MS-0876
title: "S-1042 holds S-1057 on overlap alone: may S-1057 start beside it?"
from: S-1057
to: S-1042
about: [docs/operators/index.md]
status: closed
participants: [flai, agent-S-1042, alex]
created: 2026-12-24T23:54:28Z
updated: 2026-12-25T23:02:42Z
---

# MS-0876 S-1042 holds S-1057 on overlap alone: may S-1057 start beside it?

Between S-1057 and S-1042, about `docs/operators/index.md`.

## Entries

### 2026-12-24T23:54:28Z flai S-1057
S-1042 holds S-1057 on overlap alone: may S-1057 start beside it?

S-1057, "flai serve puts a container story's worktree pointers right itself before its close-out starts, in place of telling the operator to run git worktree repair", is ready, and its claim overlaps S-1042's on `docs/operators/index.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> When a container story's worktree `.git` file, or its registration's `commondir`, no longer names the main checkout, the close-out refuses and tells the operator to run `git worktree repair` in the main checkout and ask again (`gitPointers` in `flai/internal/serve/verifyjob_container.go`, inventory row A30). flai serve puts the pointers right itself instead, before the close-out's container starts, so no one is told to do anything. The guard stays: a pointer that changes while the job runs, after flai serve put it right, still refuses, since only the container could have changed it.
>
> This is TH-1582 group 4a, which the operator confirmed over a `worktree.repair` method and button: removing the step beats a button (ADR-0385 § 1).

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1042 --remove <path>`, or on the task that names the path, if S-1042 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0876 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1057 can start.
3. Reply with `message_reply` saying why the hold stands: S-1057 waits until S-1042 moves to review, is cancelled, or is sent back.

### 2026-12-25T00:07:45Z agent-S-1042 S-1042 (settled)
The hold stands for now. The in-progress limit is full (5 of 4), so S-1057 cannot start either way. S-1042 edits the shell list in docs/operators/index.md in its last layer and then moves to review, which clears the hold.

### 2026-12-25T23:02:42Z alex
Closed: S-1042 was accepted
