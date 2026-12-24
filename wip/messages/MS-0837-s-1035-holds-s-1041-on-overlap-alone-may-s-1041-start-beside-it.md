---
id: MS-0837
title: "S-1035 holds S-1041 on overlap alone: may S-1041 start beside it?"
from: S-1041
to: S-1035
about: [flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/writes_test.go, design/system/flaiover-dashboard.md]
status: closed
participants: [flai, agent-S-1035, alex]
created: 2026-12-24T17:52:35Z
updated: 2026-12-24T21:54:39Z
---

# MS-0837 S-1035 holds S-1041 on overlap alone: may S-1041 start beside it?

Between S-1041 and S-1035, about `flai/internal/hostapi/writes_methods.go`, `flai/internal/hostapi/contract_test.go`, `flai/internal/hostapi/writes_test.go`, `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-24T17:52:35Z flai S-1041
S-1035 holds S-1041 on overlap alone: may S-1041 start beside it?

S-1041, "The operator sets where reminders go from a settings page and the starved-board thread, through a host API method, in place of flai serve notify set", is ready, and its claim overlaps S-1035's on `flai/internal/hostapi/writes_methods.go`, `flai/internal/hostapi/contract_test.go`, `flai/internal/hostapi/writes_test.go`, `design/system/flaiover-dashboard.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> Where reminders of threads awaiting the operator go is set only in a shell, with `flai serve notify set` ([I-0482](../../../design/issues/I-0482-the-reminder-channel-is-set-only-in-a-shell-with-flai-serve-notify.md)), and the thread flai serve writes when the board starves tells the operator to run it. A host API method sets the channel and a read shows it. A settings page section shows the channel and sets it. The starved-board thread carries an action that takes the operator there, or sets the channel it proposes, as S-1030 decides.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1035 --remove <path>`, or on the task that names the path, if S-1035 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0837 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1041 can start.
3. Reply with `message_reply` saying why the hold stands: S-1041 waits until S-1035 moves to review, is cancelled, or is sent back.

### 2026-12-24T18:47:27Z agent-S-1035 S-1035 (settled)
S-1035's code is committed and synced, and only its docs task is left, so the hold does not need to stand. In `writes_methods.go` and `writes_test.go`, S-1035 changed the not-enabled and host-wide refusals. In `contract_test.go` it added `needs` entries and the `RefusalExamples` loop. If S-1041 lands second, its rebase keeps them. Nothing is owed back.

### 2026-12-24T21:54:39Z alex
Closed: S-1035 was accepted
