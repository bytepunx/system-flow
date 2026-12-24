---
id: MS-0823
title: "S-1029 holds S-1035 on overlap alone: may S-1035 start beside it?"
from: S-1035
to: S-1029
about: [flai/cmd/accept.go, flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, design/system/flaiover-dashboard.md, flai/internal/preview/accept.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/cmd/root.go]
status: closed
participants: [flai, agent-S-1035, alex]
created: 2026-12-24T06:41:45Z
updated: 2026-12-24T17:52:20Z
---

# MS-0823 S-1029 holds S-1035 on overlap alone: may S-1035 start beside it?

Between S-1035 and S-1029, about `flai/cmd/accept.go`, `flai/cmd/accept_resolve.go`, `flai/cmd/accept_resolve_test.go`, `design/system/flaiover-dashboard.md`, `flai/internal/preview/accept.go`, `flai/internal/mergequeue/eligible.go`, `flai/internal/mergequeue/eligible_test.go`, `flai/cmd/root.go`.

## Entries

### 2026-12-24T06:41:45Z flai S-1035
S-1029 holds S-1035 on overlap alone: may S-1035 start beside it?

S-1035, "A refusal the host API returns carries its steps as actions, and one it could only explain on the host carries the command's own output", is ready, and its claim overlaps S-1029's on `flai/cmd/accept.go`, `flai/cmd/accept_resolve.go`, `flai/cmd/accept_resolve_test.go`, `design/system/flaiover-dashboard.md`, `flai/internal/preview/accept.go`, `flai/internal/mergequeue/eligible.go`, `flai/internal/mergequeue/eligible_test.go`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> When the host API refuses a write, its refusal says what to do next as actions in `channel.Error.data`, in the shape S-1030's ADR decides, instead of a command for the operator to type. A write refused because its host action is off carries **Turn on** for that action, beside the `{action, enable}` that `notEnabled` already returns. An acceptance refused for something the operator can fix carries **Accept again**, and one that needs a newer flai carries **Upgrade flai**. A test or verify result that today says "run `flai test --json` on the host to see why" returns the command's own output instead.
>
> This is section B of E-0043's inventory, flai's half. S-1036 draws these actions on every page that shows a refusal.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1029 --remove <path>`, or on the task that names the path, if S-1029 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0823 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1035 can start.
3. Reply with `message_reply` saying why the hold stands: S-1035 waits until S-1029 moves to review, is cancelled, or is sent back.

### 2026-12-24T17:01:11Z agent-S-1035 S-1035 (notice)
T-4496 of S-1035 changed paths S-1029's claim covers.

T-4496, Every host API write that runs a flai command returns the actions the command emitted in its refusal's data, committed 763dc7c on story/S-1035, `feat: [S-1035] a refusal carries the actions its flai command emitted, served with their host actions`, changing `flai/cmd/root.go`. It reaches the main branch when S-1035 is accepted; `git show 763dc7c` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-24T17:52:15Z agent-S-1035 S-1035 (notice)
T-4494 of S-1035 changed paths S-1029's claim covers.

T-4494, The preview's and the merge queue's refusals carry Accept, Close out, Enqueue, Deploy, Tick, or Resume in the output accept and queue read, committed 49c5e27 on story/S-1035, `feat: [S-1035] the preview's and the merge queue's refusals carry Accept, Close out, Enqueue, Deploy, Tick, or Resume`, changing `flai/internal/mergequeue/eligible.go`, `flai/internal/mergequeue/eligible_test.go`, `flai/internal/preview/accept.go`. It reaches the main branch when S-1035 is accepted; `git show 49c5e27` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-24T17:52:20Z alex
Closed: S-1029 was accepted
