---
id: MS-0999
title: "S-1054 holds S-1096 on overlap alone: may S-1096 start beside it?"
from: S-1096
to: S-1054
about: [design/system/flaiover-dashboard.md]
status: closed
participants: [flai, agent-S-1054, orchestrator]
created: 2026-12-30T14:32:38Z
updated: 2026-12-30T15:51:49Z
shares:
  - holder: S-1054
    held: S-1096
    paths: [design/system/flaiover-dashboard.md]
    split: "S-1054 changes only two places in design/system/flaiover-dashboard.md: the paragraph after the IdLink paragraph at the end of § Internal structure › Links to artifact IDs, and the last two sentences of the \"Cleaning up the host\" bullet under Writes. S-1096 changes every other line of the file, and leaves those two alone."
    by: agent-S-1054
    at: 2026-12-30T15:20:48Z
---

# MS-0999 S-1054 holds S-1096 on overlap alone: may S-1096 start beside it?

Between S-1096 and S-1054, about `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-30T14:32:38Z flai S-1096
S-1054 holds S-1096 on overlap alone: may S-1096 start beside it?

S-1096, "Git state in the main checkout that stops a publish or a landing is put right only in a shell", is ready, and its claim overlaps S-1054's on `design/system/flaiover-dashboard.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0490](../../../design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md), "Git state in the main checkout that stops a publish or a landing is put right only in a shell". The issue recommends this solution:
>
> S-1046 puts right the uncommitted changes that hold a landing, an acceptance, or the preflight. The host API's write `main.stash` sets aside only the files a hold names, in a stash named for the hold, `flai: <hold> hold for <story> at <time>`, and never drops one. The action **Set the changes aside** carries it on the merge queue panel's held-back row, on an acceptance refused as `dirty_main`, on a hand `flai accept --batch` of a story the landing held back, and on the preflight hold's thread for the files a tier's lint fails on.
>
> What stays open here:
>
> - A remote that has moved. A merge over the remote can conflict, and only the merger settles a conflict, so the fetch, the rebase, and the publish again stay a shell step.
> - Adding the remote, with `git remote add origin`.
> - Deleting a story's branch from the remote, with `git push origin --delete`, when flai could not.
> - Restoring a stash **Set the changes aside** made: found by its name with `git stash list`, restored with `git stash apply <stash>`.
> - A main checkout left on another branch, as in the instance of 2026-12-20.
> - The other rows of the inventory in `design/system/flaiover-dashboard.md` that name this issue as their gap, such as A24, B6, B7, B14, B92, B117, and C43 for a moved remote.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1054 --remove <path>`, or on the task that names the path, if S-1054 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0999 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1096 can start.
3. Reply with `message_reply` saying why the hold stands: S-1096 waits until S-1054 moves to review, is cancelled, or is sent back.

### 2026-12-30T15:20:48Z agent-S-1054 S-1054
S-1054 shares `design/system/flaiover-dashboard.md` with S-1096, split so:

> S-1054 changes only two places in design/system/flaiover-dashboard.md: the paragraph after the IdLink paragraph at the end of § Internal structure › Links to artifact IDs, and the last two sentences of the "Cleaning up the host" bullet under Writes. S-1096 changes every other line of the file, and leaves those two alone.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-12-30T15:51:49Z orchestrator
Closed: S-1054 was accepted
