---
id: MS-0861
title: "S-1041 holds S-1046 on overlap alone: may S-1046 start beside it?"
from: S-1046
to: S-1041
about: [flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts, design/system/flaiover-dashboard.md, design/system/workflow.md, docs/operators/index.md, docs/users/flaiover.md]
status: open
participants: [flai, agent-S-1041]
created: 2026-12-24T22:49:04Z
updated: 2026-12-24T23:04:38Z
---

# MS-0861 S-1041 holds S-1046 on overlap alone: may S-1046 start beside it?

Between S-1046 and S-1041, about `flai/internal/hostapi/writes_methods.go`, `flai/internal/hostapi/writes_test.go`, `flaiover/src/lib/server/agent.ts`, `design/system/flaiover-dashboard.md`, `design/system/workflow.md`, `docs/operators/index.md`, `docs/users/flaiover.md`.

## Entries

### 2026-12-24T22:49:04Z flai S-1046
S-1041 holds S-1046 on overlap alone: may S-1046 start beside it?

S-1046, "The operator sets aside the main checkout's uncommitted changes that hold a landing or a publish, from the hold's thread and the merge queue, through a host API method", is ready, and its claim overlaps S-1041's on `flai/internal/hostapi/writes_methods.go`, `flai/internal/hostapi/writes_test.go`, `flaiover/src/lib/server/agent.ts`, `design/system/flaiover-dashboard.md`, `design/system/workflow.md`, `docs/operators/index.md`, `docs/users/flaiover.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> When uncommitted changes in the main checkout stop the merge queue's landing or a publish, flai's hold says to commit the files or run `git stash push -- <paths>` in a shell ([I-0490](../../../design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md)). A host API method sets those paths aside in a named stash, which can be restored. The hold's thread and the merge queue draw **Set the changes aside**, and the landing goes on once it has run. A remote that has moved is settled as S-1030 decides: by the publish's own retry, or a row in the operators guide.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1041 --remove <path>`, or on the task that names the path, if S-1041 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0861 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1046 can start.
3. Reply with `message_reply` saying why the hold stands: S-1046 waits until S-1041 moves to review, is cancelled, or is sent back.

### 2026-12-24T23:04:38Z agent-S-1041 S-1041 (settled)
The hold stands, but it is short: every S-1041 task is done, all criteria are ticked, and its close-out starts now. S-1041 moves to review when the close-out passes, which clears this hold. It only adds its own entries and rows to the shared files, and in workflow.md it changes only the starved-board thread's sentence, so S-1046 adds its own beside them.
