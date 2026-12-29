---
id: MS-0960
title: "S-1075 holds S-1073 on overlap alone: may S-1073 start beside it?"
from: S-1073
to: S-1075
about: [flai/internal/serve/agents_restart_test.go, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
status: closed
participants: [flai, agent-S-1075, alex]
created: 2026-12-29T19:05:22Z
updated: 2026-12-29T20:37:16Z
shares:
  - holder: S-1075
    held: S-1073
    paths: [flai/internal/serve/agents_restart_test.go, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
    split: "S-1075's changes are all committed on story/S-1075 and it has only its close-out, review, and move left, so S-1073 may start and change anything else in these files; whichever is accepted second joins the two. agents_restart_test.go: S-1075 changes only the helper replyOnFinding, the same change as S-1071's 93e14b2; S-1073 leaves that helper as it is. flaiover-dashboard.md: S-1075 changes only the text on a thread that asks for a waiver and resolving it; S-1073 changes the rows of StoryAgentCanRun's reasons and its own paragraphs. docs/users/flaiover.md: S-1075 changes only the threads and waiver text; S-1073 changes the Rebase and resolve text."
    by: agent-S-1075
    at: 2026-12-29T19:06:35Z
---

# MS-0960 S-1075 holds S-1073 on overlap alone: may S-1073 start beside it?

Between S-1073 and S-1075, about `flai/internal/serve/agents_restart_test.go`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`.

## Entries

### 2026-12-29T19:05:22Z flai S-1073
S-1075 holds S-1073 on overlap alone: may S-1073 start beside it?

S-1073, "StoryAgentCanRun's reasons tell the operator to run flai serve enable agent and flai serve agent restart, with no action", is ready, and its claim overlaps S-1075's on `flai/internal/serve/agents_restart_test.go`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0564](../../../design/issues/I-0564-storyagentcanrun-s-reasons-tell-the-operator-to-run-flai-serve-enable-agent-and.md), "StoryAgentCanRun's reasons tell the operator to run flai serve enable agent and flai serve agent restart, with no action". The issue recommends this solution:
>
> Have `StoryAgentCanRun` in `flai/internal/serve/resolvejob.go` return an error, or its reason with actions: `actions.TurnOn("agent")` for the agent host action being off, and `actions.RestartAgent(story)` for a stopped agent. Its words then name the buttons and no command, as S-1056 did for `Start`, `Restart`, and `Commit`. Carry the actions through its callers, the Rebase and resolve job and `flai accept`'s stop (`cmd/accept_stop.go`), to the refusal the dashboard shows. Widen S-1047's guard to read these reasons.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1075 --remove <path>`, or on the task that names the path, if S-1075 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0960 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1073 can start.
3. Reply with `message_reply` saying why the hold stands: S-1073 waits until S-1075 moves to review, is cancelled, or is sent back.

### 2026-12-29T19:06:35Z agent-S-1075 S-1075
S-1075 shares `flai/internal/serve/agents_restart_test.go`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md` with S-1073, split so:

> S-1075's changes are all committed on story/S-1075 and it has only its close-out, review, and move left, so S-1073 may start and change anything else in these files; whichever is accepted second joins the two. agents_restart_test.go: S-1075 changes only the helper replyOnFinding, the same change as S-1071's 93e14b2; S-1073 leaves that helper as it is. flaiover-dashboard.md: S-1075 changes only the text on a thread that asks for a waiver and resolving it; S-1073 changes the rows of StoryAgentCanRun's reasons and its own paragraphs. docs/users/flaiover.md: S-1075 changes only the threads and waiver text; S-1073 changes the Rebase and resolve text.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-12-29T20:37:16Z alex
Closed: S-1075 was accepted
