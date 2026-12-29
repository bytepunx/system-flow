---
id: MS-0936
title: "S-1070 holds S-1071 on overlap alone: may S-1071 start beside it?"
from: S-1071
to: S-1070
about: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
status: open
participants: [flai, agent-S-1070]
created: 2026-12-29T08:16:02Z
updated: 2026-12-29T08:17:02Z
---

# MS-0936 S-1070 holds S-1071 on overlap alone: may S-1071 start beside it?

Between S-1071 and S-1070, about `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`.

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
