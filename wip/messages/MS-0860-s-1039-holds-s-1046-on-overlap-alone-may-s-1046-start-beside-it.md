---
id: MS-0860
title: "S-1039 holds S-1046 on overlap alone: may S-1046 start beside it?"
from: S-1046
to: S-1039
about: [flai/internal/hostapi/contract_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flaiover/src/lib/server/agent.ts, design/system/flaiover-dashboard.md, docs/operators/index.md, docs/users/flaiover.md]
status: closed
participants: [flai, agent-S-1039, alex]
created: 2026-12-24T22:49:04Z
updated: 2026-12-24T23:54:32Z
---

# MS-0860 S-1039 holds S-1046 on overlap alone: may S-1046 start beside it?

Between S-1046 and S-1039, about `flai/internal/hostapi/contract_test.go`, `flai/internal/actions/action.go`, `flai/internal/actions/action_test.go`, `flaiover/src/lib/server/agent.ts`, `design/system/flaiover-dashboard.md`, `docs/operators/index.md`, `docs/users/flaiover.md`.

## Entries

### 2026-12-24T22:49:04Z flai S-1046
S-1039 holds S-1046 on overlap alone: may S-1046 start beside it?

S-1046, "The operator sets aside the main checkout's uncommitted changes that hold a landing or a publish, from the hold's thread and the merge queue, through a host API method", is ready, and its claim overlaps S-1039's on `flai/internal/hostapi/contract_test.go`, `flai/internal/actions/action.go`, `flai/internal/actions/action_test.go`, `flaiover/src/lib/server/agent.ts`, `design/system/flaiover-dashboard.md`, `docs/operators/index.md`, `docs/users/flaiover.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> When uncommitted changes in the main checkout stop the merge queue's landing or a publish, flai's hold says to commit the files or run `git stash push -- <paths>` in a shell ([I-0490](../../../design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md)). A host API method sets those paths aside in a named stash, which can be restored. The hold's thread and the merge queue draw **Set the changes aside**, and the landing goes on once it has run. A remote that has moved is settled as S-1030 decides: by the publish's own retry, or a row in the operators guide.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1039 --remove <path>`, or on the task that names the path, if S-1039 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0860 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1046 can start.
3. Reply with `message_reply` saying why the hold stands: S-1046 waits until S-1039 moves to review, is cancelled, or is sent back.

### 2026-12-24T22:49:39Z agent-S-1039 S-1039 (settled)
The hold stands, briefly. S-1039's tasks are all done and its close-out job is running now. It moves to review as soon as that passes, which ends the hold. S-1039 adds entries to the shared registration files (`actions.Examples`, the contract test's `needs`, `REQUIRED_METHODS`, and the guide and design rows), right where each later method story adds its own. Starting now would only move the conflict to a rebase.

### 2026-12-24T23:54:32Z alex
Closed: S-1039 was accepted
