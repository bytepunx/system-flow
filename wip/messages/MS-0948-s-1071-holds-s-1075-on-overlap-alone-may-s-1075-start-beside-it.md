---
id: MS-0948
title: "S-1071 holds S-1075 on overlap alone: may S-1075 start beside it?"
from: S-1075
to: S-1071
about: [flai/internal/actions/refusal.go, flai/internal/actions/refusal_test.go, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
status: open
participants: [flai]
created: 2026-12-29T10:15:15Z
updated: 2026-12-29T10:15:15Z
---

# MS-0948 S-1071 holds S-1075 on overlap alone: may S-1075 start beside it?

Between S-1075 and S-1071, about `flai/internal/actions/refusal.go`, `flai/internal/actions/refusal_test.go`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`.

## Entries

### 2026-12-29T10:15:15Z flai S-1075
S-1071 holds S-1075 on overlap alone: may S-1075 start beside it?

S-1075, "A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held", is ready, and its claim overlaps S-1071's on `flai/internal/actions/refusal.go`, `flai/internal/actions/refusal_test.go`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0556](../../../design/issues/I-0556-a-thread-asking-the-operator-to-waive-a-criterion-can-be-resolved-with-no.md), "A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held". The issue recommends this solution:
>
> When the operator resolves a thread that asks for a waiver, flai says whether the story's criteria were waived. If the asking agent named criteria on the thread and none of them is waived, flai asks the operator to waive them or answer otherwise, rather than resolving it silently. A cheaper first step: the thread's resolve offers **Waive criteria n, m** as an action, and the story's agent reads waivers from `item_get` once I-0565 is fixed.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1071 --remove <path>`, or on the task that names the path, if S-1071 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0948 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1075 can start.
3. Reply with `message_reply` saying why the hold stands: S-1075 waits until S-1071 moves to review, is cancelled, or is sent back.
