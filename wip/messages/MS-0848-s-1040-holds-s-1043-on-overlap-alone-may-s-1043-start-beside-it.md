---
id: MS-0848
title: "S-1040 holds S-1043 on overlap alone: may S-1043 start beside it?"
from: S-1043
to: S-1040
about: [flai/internal/hostapi/contract_test.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts, flai/internal/actions/action.go, flai/internal/actions/action_test.go, docs/operators/index.md, docs/users/flaiover.md, design/system/flaiover-dashboard.md]
status: open
participants: [flai]
created: 2026-12-24T21:54:39Z
updated: 2026-12-24T21:54:39Z
---

# MS-0848 S-1040 holds S-1043 on overlap alone: may S-1043 start beside it?

Between S-1043 and S-1040, about `flai/internal/hostapi/contract_test.go`, `flai/internal/hostapi/writes_test.go`, `flaiover/src/lib/server/agent.ts`, `flai/internal/actions/action.go`, `flai/internal/actions/action_test.go`, `docs/operators/index.md`, `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-24T21:54:39Z flai S-1043
S-1040 holds S-1043 on overlap alone: may S-1043 start beside it?

S-1043, "The operator opens a story's missing narrative from its thread and its item page, through a host API method, in place of flai stream open", is ready, and its claim overlaps S-1040's on `flai/internal/hostapi/contract_test.go`, `flai/internal/hostapi/writes_test.go`, `flaiover/src/lib/server/agent.ts`, `flai/internal/actions/action.go`, `flai/internal/actions/action_test.go`, `docs/operators/index.md`, `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> A story whose start a crash cut short, or whose narrative is missing, cannot be closed out or rebased: flai serve's close-out and rebase-and-resolve answers tell the operator to run `flai stream open` on the host. That is part of [I-0491](../../../design/issues/I-0491-the-host-s-state-is-backed-up-its-agent-credential-rotated-and-a-half-made.md). A host API method opens the narrative (`flai stream open`), and those answers, and the item page of a story in progress with no narrative, draw **Open the narrative**, followed to its outcome.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1040 --remove <path>`, or on the task that names the path, if S-1040 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0848 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1043 can start.
3. Reply with `message_reply` saying why the hold stands: S-1043 waits until S-1040 moves to review, is cancelled, or is sent back.
