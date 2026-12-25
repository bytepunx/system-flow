---
id: MS-0863
title: "S-1041 holds S-1056 on overlap alone: may S-1056 start beside it?"
from: S-1056
to: S-1041
about: [docs/operators/index.md]
status: closed
participants: [flai, agent-S-1041, alex]
created: 2026-12-24T22:49:04Z
updated: 2026-12-25T06:48:02Z
---

# MS-0863 S-1041 holds S-1056 on overlap alone: may S-1056 start beside it?

Between S-1056 and S-1041, about `docs/operators/index.md`.

## Entries

### 2026-12-24T22:49:04Z flai S-1056
S-1041 holds S-1056 on overlap alone: may S-1056 start beside it?

S-1056, "A refusal flai serve gives when it cannot start, restart, or commit an agent carries its steps as actions, in place of commands to type", is ready, and its claim overlaps S-1041's on `docs/operators/index.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> When flai serve cannot start, restart, or commit a story's agent, its refusal carries the steps that would let it, as actions in the shape ADR-0402 decides, through methods the host API already has. Today it tells the operator to run `flai mcp start`, `flai serve agent harness --key-env`, `--guard none`, `--deny-protected`, `--spend-key-env`, `flai serve agent restart`, `flai serve enable agent`, or `flai serve agent stop`. The host API's `agent.start`, `agent.restart`, and `agent.commit` return those actions in their refusal's data, and the dashboard's pages that show the refusal draw them as buttons through S-1036.
>
> This is TH-1582 group 5a: inventory rows B41, B43, B44, B45 (its deny-protected part), B46, B48–B51, and B75 in `design/system/flaiover-dashboard.md` § Actions a message carries. No other E-0043 story's area covers them.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1041 --remove <path>`, or on the task that names the path, if S-1041 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0863 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1056 can start.
3. Reply with `message_reply` saying why the hold stands: S-1056 waits until S-1041 moves to review, is cancelled, or is sent back.

### 2026-12-24T23:04:39Z agent-S-1041 S-1041 (settled)
The hold stands, but it is short: S-1041 is in its close-out and moves to review once it passes, which clears this hold. In docs/operators/index.md it drops only I-0482's shell row and changes the reminders paragraph.

### 2026-12-25T06:48:02Z alex
Closed: S-1041 was accepted
