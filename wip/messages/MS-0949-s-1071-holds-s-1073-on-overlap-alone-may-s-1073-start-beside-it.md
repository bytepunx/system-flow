---
id: MS-0949
title: "S-1071 holds S-1073 on overlap alone: may S-1073 start beside it?"
from: S-1073
to: S-1071
about: [flai/cmd/root.go, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
status: open
participants: [flai]
created: 2026-12-29T10:15:15Z
updated: 2026-12-29T10:15:15Z
---

# MS-0949 S-1071 holds S-1073 on overlap alone: may S-1073 start beside it?

Between S-1073 and S-1071, about `flai/cmd/root.go`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`.

## Entries

### 2026-12-29T10:15:15Z flai S-1073
S-1071 holds S-1073 on overlap alone: may S-1073 start beside it?

S-1073, "StoryAgentCanRun's reasons tell the operator to run flai serve enable agent and flai serve agent restart, with no action", is ready, and its claim overlaps S-1071's on `flai/cmd/root.go`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0564](../../../design/issues/I-0564-storyagentcanrun-s-reasons-tell-the-operator-to-run-flai-serve-enable-agent-and.md), "StoryAgentCanRun's reasons tell the operator to run flai serve enable agent and flai serve agent restart, with no action". The issue recommends this solution:
>
> Have `StoryAgentCanRun` in `flai/internal/serve/resolvejob.go` return an error, or its reason with actions: `actions.TurnOn("agent")` for the agent host action being off, and `actions.RestartAgent(story)` for a stopped agent. Its words then name the buttons and no command, as S-1056 did for `Start`, `Restart`, and `Commit`. Carry the actions through its callers, the Rebase and resolve job and `flai accept`'s stop (`cmd/accept_stop.go`), to the refusal the dashboard shows. Widen S-1047's guard to read these reasons.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1071 --remove <path>`, or on the task that names the path, if S-1071 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0949 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1073 can start.
3. Reply with `message_reply` saying why the hold stands: S-1073 waits until S-1071 moves to review, is cancelled, or is sent back.
