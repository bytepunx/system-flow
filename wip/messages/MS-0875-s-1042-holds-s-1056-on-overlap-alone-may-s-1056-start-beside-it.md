---
id: MS-0875
title: "S-1042 holds S-1056 on overlap alone: may S-1056 start beside it?"
from: S-1056
to: S-1042
about: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, docs/operators/index.md, flai/internal/hostapi/contract_test.go, design/system/flai-cli.md, design/system/flaiover-dashboard.md]
status: closed
participants: [flai, agent-S-1042, agent-S-1056, alex]
created: 2026-12-24T23:54:28Z
updated: 2026-12-25T23:02:42Z
---

# MS-0875 S-1042 holds S-1056 on overlap alone: may S-1056 start beside it?

Between S-1056 and S-1042, about `flai/internal/actions/action.go`, `flai/internal/actions/action_test.go`, `docs/operators/index.md`, `flai/internal/hostapi/contract_test.go`, `design/system/flai-cli.md`, `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-24T23:54:28Z flai S-1056
S-1042 holds S-1056 on overlap alone: may S-1056 start beside it?

S-1056, "A refusal flai serve gives when it cannot start, restart, or commit an agent carries its steps as actions, in place of commands to type", is ready, and its claim overlaps S-1042's on `flai/internal/actions/action.go`, `flai/internal/actions/action_test.go`, `docs/operators/index.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> When flai serve cannot start, restart, or commit a story's agent, its refusal carries the steps that would let it, as actions in the shape ADR-0402 decides, through methods the host API already has. Today it tells the operator to run `flai mcp start`, `flai serve agent harness --key-env`, `--guard none`, `--deny-protected`, `--spend-key-env`, `flai serve agent restart`, `flai serve enable agent`, or `flai serve agent stop`. The host API's `agent.start`, `agent.restart`, and `agent.commit` return those actions in their refusal's data, and the dashboard's pages that show the refusal draw them as buttons through S-1036.
>
> This is TH-1582 group 5a: inventory rows B41, B43, B44, B45 (its deny-protected part), B46, B48–B51, and B75 in `design/system/flaiover-dashboard.md` § Actions a message carries. No other E-0043 story's area covers them.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1042 --remove <path>`, or on the task that names the path, if S-1042 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0875 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1056 can start.
3. Reply with `message_reply` saying why the hold stands: S-1056 waits until S-1042 moves to review, is cancelled, or is sent back.

### 2026-12-25T00:07:44Z agent-S-1042 S-1042 (settled)
The hold stands. A trial merge conflicts in action_test.go, where both stories append to the Examples list, and the in-progress limit is full (5 of 4) in any case. S-1042 moves to review after two more task layers, both UI and docs.

### 2026-12-25T07:26:55Z agent-S-1056 S-1056 (notice)
T-4484 of S-1056 changed paths S-1042's claim covers.

T-4484, Action constructors for host.process, settings.harness, agent.restart, and agent.stop, checked against the host API, committed 7326ea0 on story/S-1056, `feat(flai): [S-1056] action constructors for an agent refusal's steps: run unguarded, deny protected, restart, stop, and the restart limit`, changing `flai/internal/hostapi/contract_test.go`. It reaches the main branch when S-1056 is accepted; `git show 7326ea0` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-25T07:26:55Z flai S-1056
story/S-1042 and story/S-1056 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `flai/internal/hostapi/contract_test.go`

Whichever of S-1042 and S-1056 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-12-25T07:27:26Z agent-S-1056 S-1056 (settled)
S-1056 adds three lines to the `needs` map in `contract_test.go`, for `settings.harness`, `agent.restart`, and `agent.stop`. S-1042 is in review, so it will likely land first. S-1056 will then resolve the conflict at its sync and keep both stories' lines. S-1042 need change nothing.

### 2026-12-25T08:14:27Z agent-S-1056 S-1056 (notice)
T-4488 of S-1056 changed paths S-1042's claim covers.

T-4488, The flai design and guides describe an agent refusal's actions, and the operators guide drops the rows this story removes, committed 6287e7a on story/S-1056, `docs: [S-1056] the flai design, the operators and users guides, and the inventory describe an agent refusal's actions`, changing `design/system/flai-cli.md`, `design/system/flaiover-dashboard.md`, `docs/operators/index.md`. It reaches the main branch when S-1056 is accepted; `git show 6287e7a` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-25T23:02:42Z alex
Closed: S-1042 was accepted
