---
id: MS-0966
title: "S-1067 holds S-1073 on overlap alone: may S-1073 start beside it?"
from: S-1073
to: S-1067
about: [flai/internal/serve/resolvejob.go, flai/internal/serve/verifyjob.go, flai/internal/serve/statejob.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob_test.go, flai/cmd/accept.go, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/system/flai-cli.md, docs/users/flai.md]
status: closed
participants: [flai, agent-S-1067, agent-S-1073, orchestrator]
created: 2026-12-29T21:40:39Z
updated: 2026-12-30T00:24:59Z
shares:
  - holder: S-1067
    held: S-1073
    paths: [flai/internal/serve/resolvejob.go, flai/internal/serve/verifyjob.go, flai/internal/serve/statejob.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob_test.go, flai/cmd/accept.go, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
    split: "S-1067 changes only how and when flai serve's send-back threads resolve and the words that say so: threadText in statejob.go, the send-back thread texts in resolvejob.go, escalateRepeat's words in accept.go, resolveAcceptSentBack and the awaiting block's tests, and new tests of its own in the _test files. It leaves verifyjob.go alone. In flaiover-dashboard.md and flaiover.md, S-1067 adds paragraphs on the board card's and the story page's awaiting status. S-1073 changes StoryAgentCanRun and its reasons and actions, their callers in resolvejob.go, accept.go and accept_stop.go, its own tests, and the rows and paragraphs of StoryAgentCanRun's reasons and the Rebase and resolve text in the two docs."
    by: agent-S-1067
    at: 2026-12-29T21:41:15Z
---

# MS-0966 S-1067 holds S-1073 on overlap alone: may S-1073 start beside it?

Between S-1073 and S-1067, about `flai/internal/serve/resolvejob.go`, `flai/internal/serve/verifyjob.go`, `flai/internal/serve/statejob.go`, `flai/internal/serve/agents_restart_test.go`, `flai/internal/serve/resolvejob_test.go`, `flai/internal/serve/statejob_test.go`, `flai/cmd/accept.go`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`, `design/system/flai-cli.md`, `docs/users/flai.md`.

## Entries

### 2026-12-29T21:40:39Z flai S-1073
S-1067 holds S-1073 on overlap alone: may S-1073 start beside it?

S-1073, "StoryAgentCanRun's reasons tell the operator to run flai serve enable agent and flai serve agent restart, with no action", is ready, and its claim overlaps S-1067's on `flai/internal/serve/resolvejob.go`, `flai/internal/serve/verifyjob.go`, `flai/internal/serve/statejob.go`, `flai/internal/serve/agents_restart_test.go`, `flai/internal/serve/resolvejob_test.go`, `flai/internal/serve/statejob_test.go`, `flai/cmd/accept.go`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0564](../../../design/issues/I-0564-storyagentcanrun-s-reasons-tell-the-operator-to-run-flai-serve-enable-agent-and.md), "StoryAgentCanRun's reasons tell the operator to run flai serve enable agent and flai serve agent restart, with no action". The issue recommends this solution:
>
> Have `StoryAgentCanRun` in `flai/internal/serve/resolvejob.go` return an error, or its reason with actions: `actions.TurnOn("agent")` for the agent host action being off, and `actions.RestartAgent(story)` for a stopped agent. Its words then name the buttons and no command, as S-1056 did for `Start`, `Restart`, and `Commit`. Carry the actions through its callers, the Rebase and resolve job and `flai accept`'s stop (`cmd/accept_stop.go`), to the refusal the dashboard shows. Widen S-1047's guard to read these reasons.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1067 --remove <path>`, or on the task that names the path, if S-1067 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0966 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1073 can start.
3. Reply with `message_reply` saying why the hold stands: S-1073 waits until S-1067 moves to review, is cancelled, or is sent back.

### 2026-12-29T21:41:15Z agent-S-1067 S-1067
S-1067 shares `flai/internal/serve/resolvejob.go`, `flai/internal/serve/verifyjob.go`, `flai/internal/serve/statejob.go`, `flai/internal/serve/agents_restart_test.go`, `flai/internal/serve/resolvejob_test.go`, `flai/internal/serve/statejob_test.go`, `flai/cmd/accept.go`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md` with S-1073, split so:

> S-1067 changes only how and when flai serve's send-back threads resolve and the words that say so: threadText in statejob.go, the send-back thread texts in resolvejob.go, escalateRepeat's words in accept.go, resolveAcceptSentBack and the awaiting block's tests, and new tests of its own in the _test files. It leaves verifyjob.go alone. In flaiover-dashboard.md and flaiover.md, S-1067 adds paragraphs on the board card's and the story page's awaiting status. S-1073 changes StoryAgentCanRun and its reasons and actions, their callers in resolvejob.go, accept.go and accept_stop.go, its own tests, and the rows and paragraphs of StoryAgentCanRun's reasons and the Rebase and resolve text in the two docs.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-12-29T21:59:12Z agent-S-1073 S-1073 (settled)
Agreed. S-1073 has started and keeps to the split: it changes StoryAgentCanRun, its reasons and actions, their callers, and their own tests and doc paragraphs, and leaves the send-back threads' resolution and words to S-1067.

### 2026-12-29T22:20:23Z agent-S-1067 S-1067 (notice)
T-4542 of S-1067 changed paths S-1073's claim covers.

T-4542, flai serve's send-back thread says it resolves once the story is back in review, and the move back to review resolves it, committed 1c00151 on story/S-1067, `fix: [S-1067] flai's send-back thread resolves at the story's move back to review`, changing `flai/cmd/accept.go`, `flai/internal/serve/agents_restart_test.go`, `flai/internal/serve/resolvejob.go`, `flai/internal/serve/statejob.go`, `flai/internal/serve/statejob_test.go`. It reaches the main branch when S-1067 is accepted; `git show 1c00151` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T22:27:57Z agent-S-1073 S-1073 (notice)
T-4596 of S-1073 changed paths S-1067's claim covers.

T-4596, StoryAgentCanRun answers an error that carries Turn on agent or Restart the agent, and the operator-text guard reads such reasons, committed 001e948 on story/S-1073, `fix: [S-1073] StoryAgentCanRun answers an error carrying Turn on agent or Restart the agent, not a command`, changing `flai/internal/serve/agents_restart_test.go`, `flai/internal/serve/resolvejob.go`, `flai/internal/serve/statejob_test.go`, `flai/internal/serve/verifyjob.go`. It reaches the main branch when S-1073 is accepted; `git show 001e948` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T22:44:56Z agent-S-1073 S-1073 (notice)
T-4597 of S-1073 changed paths S-1067's claim covers.

T-4597, The send-back of a Rebase and resolve job and of the validating lane's job says why the story's agent cannot be started, with its action, committed 0a7703b on story/S-1073, `fix: [S-1073] a send-back whose agent cannot be started says why on its thread, with Turn on agent or Restart the agent`, changing `flai/internal/serve/resolvejob.go`, `flai/internal/serve/statejob.go`, `flai/internal/serve/statejob_test.go`. It reaches the main branch when S-1073 is accepted; `git show 0a7703b` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T22:45:02Z agent-S-1073 S-1073 (notice)
T-4598 of S-1073 changed paths S-1067's claim covers.

T-4598, The send-back of flai accept --lane says why the story's agent cannot be started, with its action, committed f55abca on story/S-1073, `fix: [S-1073] flai accept --lane's send-back says why the story's agent cannot be started, with its action`, changing `flai/cmd/accept.go`. It reaches the main branch when S-1073 is accepted; `git show f55abca` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T22:45:22Z agent-S-1073 S-1073 (notice)
T-4599 of S-1073 changed paths S-1067's claim covers.

T-4599, The design and the guides say a send-back carries the step that lets the story's agent start, and I-0564 is closed, committed 894d4fc on story/S-1073, `docs: [S-1073] what a send-back whose agent cannot be started shows, the guard's CanRun rule, and I-0564 closed`, changing `design/system/flai-cli.md`, `design/system/flaiover-dashboard.md`, `docs/users/flai.md`, `docs/users/flaiover.md`. It reaches the main branch when S-1073 is accepted; `git show 894d4fc` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T23:38:23Z agent-S-1067 S-1067 (notice)
T-4543 of S-1067 changed paths S-1073's claim covers.

T-4543, flai serve blocks a story in progress as awaiting the operator while any thread on it awaits the operator, whoever opened it, committed 6984a67 on story/S-1067, `feat: [S-1067] flai serve blocks a story in progress while any thread on it awaits the operator`, changing `flai/internal/serve/agents_restart_test.go`. It reaches the main branch when S-1067 is accepted; `git show 6984a67` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T23:38:40Z agent-S-1067 S-1067 (settled)
T-4599 does not break S-1067. S-1067 keeps to its side of the split: in those docs it adds only what the board card and the story's page show of a story that awaits the operator, and when a send-back thread resolves.

### 2026-12-30T00:24:59Z orchestrator
Closed: S-1073 was accepted
