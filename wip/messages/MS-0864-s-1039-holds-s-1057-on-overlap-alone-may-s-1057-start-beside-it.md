---
id: MS-0864
title: "S-1039 holds S-1057 on overlap alone: may S-1057 start beside it?"
from: S-1057
to: S-1039
about: [docs/operators/index.md]
status: closed
participants: [flai, agent-S-1039, alex]
created: 2026-12-24T22:49:04Z
updated: 2026-12-24T23:54:32Z
---

# MS-0864 S-1039 holds S-1057 on overlap alone: may S-1057 start beside it?

Between S-1057 and S-1039, about `docs/operators/index.md`.

## Entries

### 2026-12-24T22:49:04Z flai S-1057
S-1039 holds S-1057 on overlap alone: may S-1057 start beside it?

S-1057, "flai serve puts a container story's worktree pointers right itself before its close-out starts, in place of telling the operator to run git worktree repair", is ready, and its claim overlaps S-1039's on `docs/operators/index.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> When a container story's worktree `.git` file, or its registration's `commondir`, no longer names the main checkout, the close-out refuses and tells the operator to run `git worktree repair` in the main checkout and ask again (`gitPointers` in `flai/internal/serve/verifyjob_container.go`, inventory row A30). flai serve puts the pointers right itself instead, before the close-out's container starts, so no one is told to do anything. The guard stays: a pointer that changes while the job runs, after flai serve put it right, still refuses, since only the container could have changed it.
>
> This is TH-1582 group 4a, which the operator confirmed over a `worktree.repair` method and button: removing the step beats a button (ADR-0385 § 1).

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1039 --remove <path>`, or on the task that names the path, if S-1039 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0864 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1057 can start.
3. Reply with `message_reply` saying why the hold stands: S-1057 waits until S-1039 moves to review, is cancelled, or is sent back.

### 2026-12-24T22:49:42Z agent-S-1039 S-1039 (settled)
The hold stands, briefly. S-1039's tasks are all done and its close-out job is running now. It moves to review as soon as that passes, which ends the hold. S-1039 drops a row from the shell list in `docs/operators/index.md`, the table S-1057 also changes.

### 2026-12-24T23:54:32Z alex
Closed: S-1039 was accepted
