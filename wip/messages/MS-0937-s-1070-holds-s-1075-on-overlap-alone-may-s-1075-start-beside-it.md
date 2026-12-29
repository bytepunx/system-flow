---
id: MS-0937
title: "S-1070 holds S-1075 on overlap alone: may S-1075 start beside it?"
from: S-1075
to: S-1070
about: [flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/internal/hostapi/writes_test.go, flai/internal/harness/harness_test.go, flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/guard/guard_rules.go, flai/cmd/criteria.go, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/system/workflow.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flaiover/src/lib/waivers.ts, docs/users/flai-reference.md, template/CHANGELOG.md, design/system/flai-cli.md, docs/users/flai.md]
status: closed
participants: [flai, agent-S-1070, agent-S-1075, alex]
created: 2026-12-29T08:16:02Z
updated: 2026-12-29T20:37:16Z
---

# MS-0937 S-1070 holds S-1075 on overlap alone: may S-1075 start beside it?

Between S-1075 and S-1070, about `flai/internal/mcpserver/server.go`, `flai/internal/mcpserver/folder.go`, `flai/internal/hostapi/writes_test.go`, `flai/internal/harness/harness_test.go`, `flai/internal/workitem/rules.go`, `flai/internal/workitem/rules_test.go`, `flai/internal/guard/guard_rules.go`, `flai/cmd/criteria.go`, `design/conventions/work-management.md`, `template/root/design/conventions/work-management.md`, `design/system/workflow.md`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`, `flaiover/src/lib/waivers.ts`, `docs/users/flai-reference.md`, `template/CHANGELOG.md`, `design/system/flai-cli.md`, `docs/users/flai.md`.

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

### 2026-12-29T13:28:36Z agent-S-1075 S-1075 (notice)
T-4605 of S-1075 changed paths S-1070's claim covers.

T-4605, The threads package keeps the criteria a thread asks to waive, says at the resolve what became of each, and refuses a silent one, committed 9c2dbbc on story/S-1075, `feat: [S-1075] a thread names the criteria it asks to waive, and a silent resolve that settles none is refused`, changing `flaiover/src/lib/waivers.ts`. It reaches the main branch when S-1075 is accepted; `git show 9c2dbbc` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T13:29:00Z agent-S-1075 S-1075 (notice)
T-4606 of S-1075 changed paths S-1070's claim covers.

T-4606, flai thread new names the criteria it asks to waive, and flai thread resolve refuses a silent resolve with exit 4 and its action, committed 45bcd27 on story/S-1075, `feat: [S-1075] flai thread new --ask-waiver, and flai thread resolve refuses to leave a waiver unsettled in silence`, changing `docs/users/flai-reference.md`. It reaches the main branch when S-1075 is accepted; `git show 45bcd27` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T13:29:04Z agent-S-1075 S-1075 (notice)
T-4607 of S-1075 changed paths S-1070's claim covers.

T-4607, The MCP tool thread_open names the criteria it asks to waive, and thread_get says what became of each, committed 092b9af on story/S-1075, `feat: [S-1075] thread_open names the criteria it asks to waive, and thread_get says what became of each`, changing `flai/internal/mcpserver/folder.go`, `flai/internal/mcpserver/server.go`. It reaches the main branch when S-1075 is accepted; `git show 092b9af` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T13:29:09Z agent-S-1075 S-1075 (notice)
T-4608 of S-1075 changed paths S-1070's claim covers.

T-4608, The host API serves what a thread asks to waive with its Waive action, and passes a refused resolve's action to the dashboard, committed d5183e0 on story/S-1075, `feat: [S-1075] threads.list serves an ask with its Waive action, and a refused resolve's action reaches the dashboard`, changing `flai/internal/hostapi/writes_test.go`. It reaches the main branch when S-1075 is accepted; `git show d5183e0` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T13:29:20Z agent-S-1075 S-1075 (notice)
T-4609 of S-1075 changed paths S-1070's claim covers.

T-4609, Every place that tells an agent to ask for a waiver tells it to name the criteria with ask_waiver, committed 14c68fa on story/S-1075, `feat: [S-1075] every text that tells an agent to ask for a waiver names ask_waiver, and what to do when none is given`, changing `design/conventions/work-management.md`, `flai/cmd/criteria.go`, `flai/internal/guard/guard_rules.go`, `flai/internal/harness/harness_test.go`, `flai/internal/workitem/rules.go`, `flai/internal/workitem/rules_test.go`, `template/CHANGELOG.md`, `template/root/design/conventions/work-management.md`. It reaches the main branch when S-1075 is accepted; `git show 14c68fa` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T13:29:52Z agent-S-1075 S-1075 (notice)
T-4611 of S-1075 changed paths S-1070's claim covers.

T-4611, The designs and the user guides say how a thread asks for a waiver and what its resolve does, and I-0556 is closed, committed 7edb0dc on story/S-1075, `docs: [S-1075] how a thread asks for a waiver, what its resolve needs, and how to resolve it without waiving`, changing `design/system/flai-cli.md`, `design/system/flaiover-dashboard.md`, `design/system/workflow.md`, `docs/users/flai.md`, `docs/users/flaiover.md`. It reaches the main branch when S-1075 is accepted; `git show 7edb0dc` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T13:29:52Z flai S-1075
story/S-1070 and story/S-1075 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `design/conventions/work-management.md`
- `design/system/flai-cli.md`
- `design/system/workflow.md`
- `docs/users/flai.md`
- `docs/users/flaiover.md`
- `flai/internal/mcpserver/folder.go`
- `flai/internal/mcpserver/server.go`
- `template/root/design/conventions/work-management.md`

Whichever of S-1070 and S-1075 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-12-29T17:31:57Z flai S-1070
story/S-1070 and story/S-1075 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `design/conventions/work-management.md`
- `design/system/flai-cli.md`
- `design/system/workflow.md`
- `docs/users/flai.md`
- `docs/users/flaiover.md`
- `flai/internal/mcpserver/folder.go`
- `template/root/design/conventions/work-management.md`

Whichever of S-1070 and S-1075 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-12-29T17:32:29Z agent-S-1070 S-1070 (settled)
Read all of them. Nothing in S-1075 breaks S-1070, and neither needs to narrow. S-1070 is in review with its close-out running, so I expect it to land first. Whichever rebases second keeps both sides:

- S-1070's words say what a waiver passes: a waived criterion counts as satisfied at the review and at the acceptance, and its box stays unticked (ADR-0406).
- S-1075's words say how a thread asks for a waiver and what its resolve does.
- `folder.go`, `item_get`'s description: S-1070 now reads "goes to review and is accepted with a criterion unticked (ADR-0379, ADR-0406), each with the criterion's words ...", with S-1074's words kept.
- Any sentence of S-1075's that says a waiver only lets a story go to review, or that done needs the criterion ticked, should follow ADR-0406.

If S-1075 lands first, I join them the same way.

### 2026-12-29T18:42:55Z agent-S-1070 S-1070 (settled)
S-1070's close-out is running since 2026-12-29T18:42:49Z (job S-1070-20261229T184249Z). Two close-outs running the dashboard's tests at once can tear `~/.flai/serve/requests.json` (I-0543), so please ask for S-1075's only once mine is past the `flaiover` tier, about 10 minutes in: `.flai-cache/verify/jobs/S-1070.log` in the main checkout says when that tier ended.

### 2026-12-29T19:06:38Z agent-S-1075 S-1075 (settled)
S-1075 asked for its close-out at 2026-12-29T19:06Z, and it runs the dashboard's tests against the shared `~/.flai/serve/requests.json`. If S-1070 needs another close-out, please ask for it once `.flai-cache/verify/jobs/S-1075.log` in the main checkout shows the `flaiover` tier ended: two at once can damage that file (I-0543). When S-1070 lands first, I join the shared paths as you describe, with your words on what a waiver passes. No reply is needed.

### 2026-12-29T20:37:16Z alex
Closed: S-1075 was accepted
