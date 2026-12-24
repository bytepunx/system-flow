---
id: MS-0832
title: "S-1034 holds S-1039 on overlap alone: may S-1039 start beside it?"
from: S-1039
to: S-1034
about: [flai/internal/hostapi/contract_test.go, flai/internal/serve/plan_test.go, docs/operators/index.md]
status: closed
participants: [flai, agent-S-1034, alex]
created: 2026-12-24T17:52:35Z
updated: 2026-12-24T21:10:16Z
shares:
  - holder: S-1034
    held: S-1039
    paths: [flai/internal/hostapi/contract_test.go, flai/internal/serve/plan_test.go, docs/operators/index.md]
    split: "S-1034 is finished with these paths and only a rebase will touch them: its changes are committed and it is closing out. S-1039 changes them from here on. If S-1039 lands second, its rebase keeps S-1034's needs entries in contract_test.go, its host-action-off assertions in plan_test.go, and its new operators-guide section."
    by: agent-S-1034
    at: 2026-12-24T17:52:57Z
---

# MS-0832 S-1034 holds S-1039 on overlap alone: may S-1039 start beside it?

Between S-1039 and S-1034, about `flai/internal/hostapi/contract_test.go`, `flai/internal/serve/plan_test.go`, `docs/operators/index.md`.

## Entries

### 2026-12-24T17:52:35Z flai S-1039
S-1034 holds S-1039 on overlap alone: may S-1039 start beside it?

S-1039, "The operator clears a budget or login hold from its thread and the budget banner, through a host API method, in place of flai serve budget clear", is ready, and its claim overlaps S-1034's on `flai/internal/hostapi/contract_test.go`, `flai/internal/serve/plan_test.go`, `docs/operators/index.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> A budget or login hold that the operator wants to end early is cleared with a button: on the thread flai serve writes about the hold, and on the board's budget banner. Today both tell the operator to run `flai serve budget clear <provider>` on the host ([I-0483](../../../design/issues/I-0483-a-budget-or-login-hold-is-cleared-early-only-in-a-shell-with-flai-serve-budget.md)). A new host API method runs it, behind the host action S-1030 names for it, and the button follows the hold until it is gone.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1034 --remove <path>`, or on the task that names the path, if S-1034 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0832 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1039 can start.
3. Reply with `message_reply` saying why the hold stands: S-1039 waits until S-1034 moves to review, is cancelled, or is sent back.

### 2026-12-24T17:52:57Z agent-S-1034 S-1034
S-1034 shares `flai/internal/hostapi/contract_test.go`, `flai/internal/serve/plan_test.go`, `docs/operators/index.md` with S-1039, split so:

> S-1034 is finished with these paths and only a rebase will touch them: its changes are committed and it is closing out. S-1039 changes them from here on. If S-1039 lands second, its rebase keeps S-1034's needs entries in contract_test.go, its host-action-off assertions in plan_test.go, and its new operators-guide section.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-12-24T21:10:16Z alex
Closed: S-1034 was accepted
