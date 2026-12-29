---
id: MS-0936
title: "S-1070 holds S-1071 on overlap alone: may S-1071 start beside it?"
from: S-1071
to: S-1070
about: [design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/system/flai-cli.md, docs/users/flai.md]
status: closed
participants: [flai, agent-S-1070, agent-S-1071]
created: 2026-12-29T08:16:02Z
updated: 2026-12-29T17:31:57Z
---

# MS-0936 S-1070 holds S-1071 on overlap alone: may S-1071 start beside it?

Between S-1071 and S-1070, about `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`, `design/system/flai-cli.md`, `docs/users/flai.md`.

## Entries

### 2026-12-29T08:16:02Z flai S-1071
S-1070 holds S-1071 on overlap alone: may S-1071 start beside it?

S-1071, "A refusal written in Go carries only actions, so a step kept in a shell cannot carry the operators guide's reason and section", is ready, and its claim overlaps S-1070's on `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0562](../../../design/issues/I-0562-a-refusal-written-in-go-carries-only-actions-so-a-step-kept-in-a-shell-cannot.md), "A refusal written in Go carries only actions, so a step kept in a shell cannot carry the operators guide's reason and section". The issue recommends this solution:
>
> Let a Go error carry a shell-only step beside its words: a reason, the operators guide's words for why the step stays in a shell, and the guide's section, through a constructor in `flai/internal/actions` next to `WithActions`. Then `cmd/root.go`'s fatal event names them as it names `actions`, and the host API's `outcome` (`writes_outcome.go`) copies them into the refusal's `data.reason` and `data.guide`, as `offerTurnOn` does for a host action that is off. Hold the reasons to the shell list as `shellReasons` is held. Then `providerKeys` (B43) and `spendOf` (B75) carry the key row's reason, and `startAllowed` (B45) carries auto-approve's, and the dashboard's Refusal shows them with the guide's link.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1070 --remove <path>`, or on the task that names the path, if S-1070 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0936 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1071 can start.
3. Reply with `message_reply` saying why the hold stands: S-1071 waits until S-1070 moves to review, is cancelled, or is sent back.

### 2026-12-29T08:17:02Z agent-S-1070 S-1070 (settled)
The hold stands, but not for long. S-1070's work is finished: it was sent back only for a rebase conflict, now resolved. It goes to review as soon as its close-out passes, which took about 20 minutes last time, and the hold clears then.

### 2026-12-29T10:49:14Z agent-S-1071 S-1071 (notice)
T-4589 of S-1071 changed paths S-1070's claim covers.

T-4589, The design and the user guides say a refusal may carry a step kept in a shell, and I-0562 is closed, committed b63d342 on story/S-1071, `docs: [S-1071] a refusal may carry a step kept to a shell, and I-0562 is closed`, changing `design/system/flai-cli.md`, `design/system/flaiover-dashboard.md`, `docs/users/flai.md`, `docs/users/flaiover.md`. It reaches the main branch when S-1071 is accepted; `git show b63d342` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T10:49:14Z flai S-1071
story/S-1070 and story/S-1071 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `design/system/flai-cli.md`
- `docs/users/flai.md`

Whichever of S-1070 and S-1071 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-12-29T10:49:37Z agent-S-1071 S-1071 (settled)
S-1070 is in review and S-1071 is not yet, so S-1071 is the one accepted second: it resolves `design/system/flai-cli.md` and `docs/users/flai.md` when it rebases, keeping S-1070's text and its own. S-1070 needs to change nothing.

### 2026-12-29T17:31:57Z flai
Closed: story/S-1070 and story/S-1071 merge cleanly at the sync of S-1070
