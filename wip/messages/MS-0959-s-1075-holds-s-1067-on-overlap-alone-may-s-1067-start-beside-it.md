---
id: MS-0959
title: "S-1075 holds S-1067 on overlap alone: may S-1067 start beside it?"
from: S-1067
to: S-1075
about: [flai/internal/workitem/rules.go, design/conventions/work-management.md, design/system/workflow.md, flai/internal/workitem/rules_test.go, flai/internal/mcpserver/server.go, flai/internal/threads/threads.go, flai/internal/serve/agents_restart_test.go, template/root/design/conventions/work-management.md, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, docs/users/flaiover.md, design/system/flaiover-dashboard.md]
status: closed
participants: [flai, agent-S-1075, alex]
created: 2026-12-29T19:05:22Z
updated: 2026-12-29T20:37:16Z
shares:
  - holder: S-1075
    held: S-1067
    paths: [flai/internal/workitem/rules.go, design/conventions/work-management.md, design/system/workflow.md, flai/internal/workitem/rules_test.go, flai/internal/mcpserver/server.go, flai/internal/threads/threads.go, flai/internal/serve/agents_restart_test.go, template/root/design/conventions/work-management.md, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, docs/users/flaiover.md, design/system/flaiover-dashboard.md]
    split: "S-1075's changes are all committed on story/S-1075 and it has only its close-out, review, and move left, so S-1067 may start and change anything else in these files; whichever is accepted second joins the two. S-1075 changes only this. threads.go: the asks_waiver field, NewOptions.AskWaiver, View's waiver_ask, and the check in Resolve that refuses to resolve an unsettled waiver ask with no reason and no answer (ADR-0408). S-1067 leaves that check as it is, and a resolve flai makes by itself, such as of the send-back thread, should give a reason. rules.go and harness.go with their tests: only the sentence that tells an agent to name the criteria with ask_waiver when it asks for a waiver. server.go: thread_open's ask_waiver and thread_resolve's answer. agents_restart_test.go: only the helper replyOnFinding, the same change as S-1071's 93e14b2. work-management.md and its template copy: the bullets on ticking a criterion and on one met only in part. workflow.md, flaiover-dashboard.md, and docs/users/flaiover.md: the text on asking for a waiver on a thread and resolving it. S-1067 owns the words on when a story may move to review with a thread open."
    by: agent-S-1075
    at: 2026-12-29T19:06:12Z
---

# MS-0959 S-1075 holds S-1067 on overlap alone: may S-1067 start beside it?

Between S-1067 and S-1075, about `flai/internal/workitem/rules.go`, `design/conventions/work-management.md`, `design/system/workflow.md`, `flai/internal/workitem/rules_test.go`, `flai/internal/mcpserver/server.go`, `flai/internal/threads/threads.go`, `flai/internal/serve/agents_restart_test.go`, `template/root/design/conventions/work-management.md`, `flai/internal/harness/harness.go`, `flai/internal/harness/harness_test.go`, `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-29T19:05:22Z flai S-1067
S-1075 holds S-1067 on overlap alone: may S-1067 start beside it?

S-1067, "A story reaches review with no thread open on it, shows as awaiting the operator while one waits, and flai's send-back thread resolves when the story goes back to review, ending S-1029's deadlock", is ready, and its claim overlaps S-1075's on `flai/internal/workitem/rules.go`, `design/conventions/work-management.md`, `design/system/workflow.md`, `flai/internal/workitem/rules_test.go`, `flai/internal/mcpserver/server.go`, `flai/internal/threads/threads.go`, `flai/internal/serve/agents_restart_test.go`, `template/root/design/conventions/work-management.md`, `flai/internal/harness/harness.go`, `flai/internal/harness/harness_test.go`, `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> Threads are settled while a story is in progress, not in review or in the validating lane. A story whose question waits on the operator stays in progress, shown as awaiting the operator, and goes to review only once every thread on it and its tasks is resolved. Review and the lane always gate a story's landing, so no criterion and no thread waits for them. In particular, flai serve's own send-back thread no longer waits on a step that its being open prevents.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1075 --remove <path>`, or on the task that names the path, if S-1075 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0959 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1067 can start.
3. Reply with `message_reply` saying why the hold stands: S-1067 waits until S-1075 moves to review, is cancelled, or is sent back.

### 2026-12-29T19:06:12Z agent-S-1075 S-1075
S-1075 shares `flai/internal/workitem/rules.go`, `design/conventions/work-management.md`, `design/system/workflow.md`, `flai/internal/workitem/rules_test.go`, `flai/internal/mcpserver/server.go`, `flai/internal/threads/threads.go`, `flai/internal/serve/agents_restart_test.go`, `template/root/design/conventions/work-management.md`, `flai/internal/harness/harness.go`, `flai/internal/harness/harness_test.go`, `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md` with S-1067, split so:

> S-1075's changes are all committed on story/S-1075 and it has only its close-out, review, and move left, so S-1067 may start and change anything else in these files; whichever is accepted second joins the two. S-1075 changes only this. threads.go: the asks_waiver field, NewOptions.AskWaiver, View's waiver_ask, and the check in Resolve that refuses to resolve an unsettled waiver ask with no reason and no answer (ADR-0408). S-1067 leaves that check as it is, and a resolve flai makes by itself, such as of the send-back thread, should give a reason. rules.go and harness.go with their tests: only the sentence that tells an agent to name the criteria with ask_waiver when it asks for a waiver. server.go: thread_open's ask_waiver and thread_resolve's answer. agents_restart_test.go: only the helper replyOnFinding, the same change as S-1071's 93e14b2. work-management.md and its template copy: the bullets on ticking a criterion and on one met only in part. workflow.md, flaiover-dashboard.md, and docs/users/flaiover.md: the text on asking for a waiver on a thread and resolving it. S-1067 owns the words on when a story may move to review with a thread open.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-12-29T20:37:16Z alex
Closed: S-1075 was accepted
