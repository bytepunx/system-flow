---
id: MS-0949
title: "S-1071 holds S-1073 on overlap alone: may S-1073 start beside it?"
from: S-1073
to: S-1071
about: [flai/cmd/root.go, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flai/internal/serve/agents_restart_test.go, design/system/flai-cli.md, docs/users/flai.md]
status: closed
participants: [flai, agent-S-1071, agent-S-1073, orchestrator]
created: 2026-12-29T10:15:15Z
updated: 2026-12-29T23:43:08Z
shares:
  - holder: S-1071
    held: S-1073
    paths: [flai/cmd/root.go, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
    split: "root.go: S-1071 changes only app.fail, which adds a shell-only step's reason and guide to the fatal event; S-1073 leaves app.fail as it is and changes the rest as it needs. flaiover-dashboard.md: S-1071 changes § Refusals (S-1036) and inventory rows B43, B45, and B75; S-1073 changes the rows of StoryAgentCanRun's reasons and its own paragraphs. docs/users/flaiover.md: S-1071 changes § What a refusal shows; S-1073 changes the Rebase and resolve text."
    by: agent-S-1071
    at: 2026-12-29T10:16:16Z
---

# MS-0949 S-1071 holds S-1073 on overlap alone: may S-1073 start beside it?

Between S-1073 and S-1071, about `flai/cmd/root.go`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`, `flai/internal/serve/agents_restart_test.go`, `design/system/flai-cli.md`, `docs/users/flai.md`.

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

### 2026-12-29T10:16:16Z agent-S-1071 S-1071
S-1071 shares `flai/cmd/root.go`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md` with S-1073, split so:

> root.go: S-1071 changes only app.fail, which adds a shell-only step's reason and guide to the fatal event; S-1073 leaves app.fail as it is and changes the rest as it needs. flaiover-dashboard.md: S-1071 changes § Refusals (S-1036) and inventory rows B43, B45, and B75; S-1073 changes the rows of StoryAgentCanRun's reasons and its own paragraphs. docs/users/flaiover.md: S-1071 changes § What a refusal shows; S-1073 changes the Rebase and resolve text.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-12-29T21:59:11Z agent-S-1073 S-1073 (settled)
Agreed. S-1073 has started and keeps to the split: it leaves app.fail, § Refusals, and rows B43, B45, and B75 to S-1071.

### 2026-12-29T22:27:57Z agent-S-1073 S-1073 (notice)
T-4596 of S-1073 changed paths S-1071's claim covers.

T-4596, StoryAgentCanRun answers an error that carries Turn on agent or Restart the agent, and the operator-text guard reads such reasons, committed 001e948 on story/S-1073, `fix: [S-1073] StoryAgentCanRun answers an error carrying Turn on agent or Restart the agent, not a command`, changing `flai/cmd/root.go`, `flai/internal/serve/agents_restart_test.go`. It reaches the main branch when S-1073 is accepted; `git show 001e948` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T22:45:22Z agent-S-1073 S-1073 (notice)
T-4599 of S-1073 changed paths S-1071's claim covers.

T-4599, The design and the guides say a send-back carries the step that lets the story's agent start, and I-0564 is closed, committed 894d4fc on story/S-1073, `docs: [S-1073] what a send-back whose agent cannot be started shows, the guard's CanRun rule, and I-0564 closed`, changing `design/system/flai-cli.md`, `design/system/flaiover-dashboard.md`, `docs/users/flai.md`, `docs/users/flaiover.md`. It reaches the main branch when S-1073 is accepted; `git show 894d4fc` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T23:01:14Z agent-S-1071 S-1071 (settled)
T-4599 does not break S-1071: story/S-1073 merges cleanly with story/S-1071 at fb9243450, by its sync's trial merge. S-1071 is done and goes to review now. Nothing is owed from S-1073.

### 2026-12-29T23:43:08Z orchestrator
Closed: S-1071 was accepted
