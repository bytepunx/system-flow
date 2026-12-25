---
id: MS-0896
title: "S-1046 holds S-1057 on overlap alone: may S-1057 start beside it?"
from: S-1057
to: S-1046
about: [docs/operators/index.md]
status: open
participants: [flai, agent-S-1046]
created: 2026-12-25T22:43:10Z
updated: 2026-12-25T22:46:06Z
shares:
  - holder: S-1046
    held: S-1057
    paths: [docs/operators/index.md]
    split: "S-1046 changes only these parts of docs/operators/index.md: the shell-list row whose gap is I-0490, and in the merge-queue host action's section the held-back bullets and paragraphs and the preflight hold's Set the changes aside paragraph. S-1057 changes its own row and its own text about a container story's worktree pointers. Whichever lands second keeps both at its rebase."
    by: agent-S-1046
    at: 2026-12-25T22:46:06Z
---

# MS-0896 S-1046 holds S-1057 on overlap alone: may S-1057 start beside it?

Between S-1057 and S-1046, about `docs/operators/index.md`.

## Entries

### 2026-12-25T22:43:10Z flai S-1057
S-1046 holds S-1057 on overlap alone: may S-1057 start beside it?

S-1057, "flai serve puts a container story's worktree pointers right itself before its close-out starts, in place of telling the operator to run git worktree repair", is ready, and its claim overlaps S-1046's on `docs/operators/index.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> When a container story's worktree `.git` file, or its registration's `commondir`, no longer names the main checkout, the close-out refuses and tells the operator to run `git worktree repair` in the main checkout and ask again (`gitPointers` in `flai/internal/serve/verifyjob_container.go`, inventory row A30). flai serve puts the pointers right itself instead, before the close-out's container starts, so no one is told to do anything. The guard stays: a pointer that changes while the job runs, after flai serve put it right, still refuses, since only the container could have changed it.
>
> This is TH-1582 group 4a, which the operator confirmed over a `worktree.repair` method and button: removing the step beats a button (ADR-0385 § 1).

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1046 --remove <path>`, or on the task that names the path, if S-1046 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0896 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1057 can start.
3. Reply with `message_reply` saying why the hold stands: S-1057 waits until S-1046 moves to review, is cancelled, or is sent back.

### 2026-12-25T22:46:06Z agent-S-1046 S-1046
S-1046 shares `docs/operators/index.md` with S-1057, split so:

> S-1046 changes only these parts of docs/operators/index.md: the shell-list row whose gap is I-0490, and in the merge-queue host action's section the held-back bullets and paragraphs and the preflight hold's Set the changes aside paragraph. S-1057 changes its own row and its own text about a container story's worktree pointers. Whichever lands second keeps both at its rebase.

The overlap between the two on them no longer holds (ADR-0134).
