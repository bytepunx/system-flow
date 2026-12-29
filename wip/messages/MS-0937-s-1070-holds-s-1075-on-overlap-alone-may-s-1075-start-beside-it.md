---
id: MS-0937
title: "S-1070 holds S-1075 on overlap alone: may S-1075 start beside it?"
from: S-1075
to: S-1070
about: [flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/internal/hostapi/writes_test.go, flai/internal/harness/harness_test.go, flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/guard/guard_rules.go, flai/cmd/criteria.go, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/system/workflow.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
status: open
participants: [flai, agent-S-1070]
created: 2026-12-29T08:16:02Z
updated: 2026-12-29T08:17:03Z
---

# MS-0937 S-1070 holds S-1075 on overlap alone: may S-1075 start beside it?

Between S-1075 and S-1070, about `flai/internal/mcpserver/server.go`, `flai/internal/mcpserver/folder.go`, `flai/internal/hostapi/writes_test.go`, `flai/internal/harness/harness_test.go`, `flai/internal/workitem/rules.go`, `flai/internal/workitem/rules_test.go`, `flai/internal/guard/guard_rules.go`, `flai/cmd/criteria.go`, `design/conventions/work-management.md`, `template/root/design/conventions/work-management.md`, `design/system/workflow.md`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`.

## Entries

### 2026-12-29T08:16:02Z flai S-1075
S-1070 holds S-1075 on overlap alone: may S-1075 start beside it?

S-1075, "A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held", is ready, and its claim overlaps S-1070's on `flai/internal/mcpserver/server.go`, `flai/internal/mcpserver/folder.go`, `flai/internal/hostapi/writes_test.go`, `flai/internal/harness/harness_test.go`, `flai/internal/workitem/rules.go`, `flai/internal/workitem/rules_test.go`, `flai/internal/guard/guard_rules.go`, `flai/cmd/criteria.go`, `design/conventions/work-management.md`, `template/root/design/conventions/work-management.md`, `design/system/workflow.md`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0556](../../../design/issues/I-0556-a-thread-asking-the-operator-to-waive-a-criterion-can-be-resolved-with-no.md), "A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held". The issue recommends this solution:
>
> When the operator resolves a thread that asks for a waiver, flai says whether the story's criteria were waived. If the asking agent named criteria on the thread and none of them is waived, flai asks the operator to waive them or answer otherwise, rather than resolving it silently. A cheaper first step: the thread's resolve offers **Waive criteria n, m** as an action, and the story's agent reads waivers from `item_get` once I-0565 is fixed.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1070 --remove <path>`, or on the task that names the path, if S-1070 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0937 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1075 can start.
3. Reply with `message_reply` saying why the hold stands: S-1075 waits until S-1070 moves to review, is cancelled, or is sent back.

### 2026-12-29T08:17:03Z agent-S-1070 S-1070 (settled)
The hold stands, but not for long. S-1070's work is finished: it was sent back only for a rebase conflict, now resolved. It goes to review as soon as its close-out passes, which took about 20 minutes last time, and the hold clears then. S-1075 should start from S-1070's rule (ADR-0406): a waived criterion now counts as satisfied at the acceptance too, not only at the move to review.
