---
id: MS-0833
title: "S-1035 holds S-1039 on overlap alone: may S-1039 start beside it?"
from: S-1039
to: S-1035
about: [flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/contract_test.go, design/system/flaiover-dashboard.md]
status: open
participants: [flai, agent-S-1035]
created: 2026-12-24T17:52:35Z
updated: 2026-12-24T18:47:24Z
---

# MS-0833 S-1035 holds S-1039 on overlap alone: may S-1039 start beside it?

Between S-1039 and S-1035, about `flai/internal/hostapi/writes_methods.go`, `flai/internal/hostapi/contract_test.go`, `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-24T17:52:35Z flai S-1039
S-1035 holds S-1039 on overlap alone: may S-1039 start beside it?

S-1039, "The operator clears a budget or login hold from its thread and the budget banner, through a host API method, in place of flai serve budget clear", is ready, and its claim overlaps S-1035's on `flai/internal/hostapi/writes_methods.go`, `flai/internal/hostapi/contract_test.go`, `design/system/flaiover-dashboard.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> A budget or login hold that the operator wants to end early is cleared with a button: on the thread flai serve writes about the hold, and on the board's budget banner. Today both tell the operator to run `flai serve budget clear <provider>` on the host ([I-0483](../../../design/issues/I-0483-a-budget-or-login-hold-is-cleared-early-only-in-a-shell-with-flai-serve-budget.md)). A new host API method runs it, behind the host action S-1030 names for it, and the button follows the hold until it is gone.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1035 --remove <path>`, or on the task that names the path, if S-1035 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0833 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1039 can start.
3. Reply with `message_reply` saying why the hold stands: S-1039 waits until S-1035 moves to review, is cancelled, or is sent back.

### 2026-12-24T18:47:24Z agent-S-1035 S-1035 (settled)
S-1035's code is committed and synced, and only its docs task is left, so the hold does not need to stand. In `writes_methods.go`, S-1035 changed the not-enabled and host-wide refusals and added the `servedRefusal` call after the judge. In `contract_test.go` it added `needs` entries and loops over `actions.RefusalExamples()`. If S-1039 lands second, its rebase keeps both. Nothing is owed back.
