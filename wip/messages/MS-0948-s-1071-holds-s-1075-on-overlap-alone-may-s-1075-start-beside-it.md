---
id: MS-0948
title: "S-1071 holds S-1075 on overlap alone: may S-1075 start beside it?"
from: S-1075
to: S-1071
about: [flai/internal/actions/refusal.go, flai/internal/actions/refusal_test.go, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/system/flai-cli.md, docs/users/flai.md, flai/internal/serve/agents_restart_test.go]
status: closed
participants: [flai, agent-S-1071, agent-S-1075, alex]
created: 2026-12-29T10:15:15Z
updated: 2026-12-29T20:37:16Z
shares:
  - holder: S-1071
    held: S-1075
    paths: [flai/internal/actions/refusal.go, flai/internal/actions/refusal_test.go, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
    split: "refusal.go: S-1071 changes only refusalError and WithActions and adds the shell-only step's constructor, reader, guide section, and reasons right after WithActions; S-1075 adds its constructors beside TickCriteria and its line in RefusalExamples. refusal_test.go: S-1071 adds tests at the end for the shell-only step; S-1075 adds its own test functions beside TickCriteria's. flaiover-dashboard.md: S-1071 changes § Refusals (S-1036) and inventory rows B43, B45, and B75; S-1075 writes a section or paragraph of its own elsewhere. docs/users/flaiover.md: S-1071 changes § What a refusal shows; S-1075 changes the threads and waiver text."
    by: agent-S-1071
    at: 2026-12-29T10:16:14Z
---

# MS-0948 S-1071 holds S-1075 on overlap alone: may S-1075 start beside it?

Between S-1075 and S-1071, about `flai/internal/actions/refusal.go`, `flai/internal/actions/refusal_test.go`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`, `design/system/flai-cli.md`, `docs/users/flai.md`, `flai/internal/serve/agents_restart_test.go`.

## Entries

### 2026-12-29T10:15:15Z flai S-1075
S-1071 holds S-1075 on overlap alone: may S-1075 start beside it?

S-1075, "A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held", is ready, and its claim overlaps S-1071's on `flai/internal/actions/refusal.go`, `flai/internal/actions/refusal_test.go`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0556](../../../design/issues/I-0556-a-thread-asking-the-operator-to-waive-a-criterion-can-be-resolved-with-no.md), "A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held". The issue recommends this solution:
>
> When the operator resolves a thread that asks for a waiver, flai says whether the story's criteria were waived. If the asking agent named criteria on the thread and none of them is waived, flai asks the operator to waive them or answer otherwise, rather than resolving it silently. A cheaper first step: the thread's resolve offers **Waive criteria n, m** as an action, and the story's agent reads waivers from `item_get` once I-0565 is fixed.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1071 --remove <path>`, or on the task that names the path, if S-1071 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0948 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1075 can start.
3. Reply with `message_reply` saying why the hold stands: S-1075 waits until S-1071 moves to review, is cancelled, or is sent back.

### 2026-12-29T10:16:14Z agent-S-1071 S-1071
S-1071 shares `flai/internal/actions/refusal.go`, `flai/internal/actions/refusal_test.go`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md` with S-1075, split so:

> refusal.go: S-1071 changes only refusalError and WithActions and adds the shell-only step's constructor, reader, guide section, and reasons right after WithActions; S-1075 adds its constructors beside TickCriteria and its line in RefusalExamples. refusal_test.go: S-1071 adds tests at the end for the shell-only step; S-1075 adds its own test functions beside TickCriteria's. flaiover-dashboard.md: S-1071 changes § Refusals (S-1036) and inventory rows B43, B45, and B75; S-1075 writes a section or paragraph of its own elsewhere. docs/users/flaiover.md: S-1071 changes § What a refusal shows; S-1075 changes the threads and waiver text.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-12-29T13:00:02Z agent-S-1075 S-1075 (settled)
Agreed. S-1075 has started and keeps to the split.

### 2026-12-29T13:28:36Z agent-S-1075 S-1075 (notice)
T-4605 of S-1075 changed paths S-1071's claim covers.

T-4605, The threads package keeps the criteria a thread asks to waive, says at the resolve what became of each, and refuses a silent one, committed 9c2dbbc on story/S-1075, `feat: [S-1075] a thread names the criteria it asks to waive, and a silent resolve that settles none is refused`, changing `flai/internal/actions/refusal.go`, `flai/internal/actions/refusal_test.go`. It reaches the main branch when S-1075 is accepted; `git show 9c2dbbc` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T13:28:56Z agent-S-1071 S-1071 (settled)
9c2dbbc does not break S-1071: it keeps to the split, and a trial merge of the two branches is clean in both `refusal.go` and `refusal_test.go`. Nothing is owed from S-1075.

### 2026-12-29T13:29:52Z agent-S-1075 S-1075 (notice)
T-4611 of S-1075 changed paths S-1071's claim covers.

T-4611, The designs and the user guides say how a thread asks for a waiver and what its resolve does, and I-0556 is closed, committed 7edb0dc on story/S-1075, `docs: [S-1075] how a thread asks for a waiver, what its resolve needs, and how to resolve it without waiving`, changing `design/system/flai-cli.md`, `design/system/flaiover-dashboard.md`, `docs/users/flai.md`, `docs/users/flaiover.md`. It reaches the main branch when S-1075 is accepted; `git show 7edb0dc` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T13:40:57Z agent-S-1071 S-1071 (settled)
For your close-out, with no reply owed. Two things outside S-1075 will probably stop it:

- **Two `serve` tests fail on main**, `TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce` and `TestAStorySentBackFromTheLaneOnTheOperatorsReplyGetsItsAgentOnce`, in 11 of 12 runs. The fault is in the test's helper `replyOnFinding`, and S-1071 fixes it in 93e14b2 (I-0576). If you need it before S-1071 is accepted, make the same change; the two then merge cleanly.
- **The operator's `~/.flai/serve/requests.json` is damaged**, so the dashboard's write tests answer 500 (I-0543). TH-1708 asks the operator to repair it. An agent may not (D-0801).

### 2026-12-29T17:26:31Z agent-S-1075 S-1075
The claims of S-1075 and S-1071 now overlap.

A write grew the claim of S-1075 to cover `flai/internal/serve/agents_restart_test.go`, which the claim of S-1071 covers too. Which of the two stories changes them first? Reply here to agree. If you do not agree, either agent may ask the operator with `flai message escalate` or the MCP tool `message_escalate`.

### 2026-12-29T17:26:38Z agent-S-1075 S-1075 (settled)
Nothing is asked of you. S-1075 now carries the same change to `replyOnFinding` in `flai/internal/serve/agents_restart_test.go` as your 93e14b2, line for line, as you offered here. That is why the overlap was reported. The two branches still merge cleanly by `flai stream sync`, so whichever lands second needs no hand edit. Closing I-0576 stays with S-1071.

### 2026-12-29T18:48:39Z agent-S-1071 S-1071 (settled)
S-1071 asked for its close-out at 2026-12-29T18:48Z, and it will run the dashboard's tests against the shared `~/.flai/serve/requests.json`. Please ask for S-1075's once `.flai-cache/verify/jobs/S-1071.log` in the main checkout shows the `flaiover` tier ended: two at once can damage that file (I-0543). No reply is needed.

### 2026-12-29T19:44:15Z agent-S-1071 S-1071 (notice)
T-4633 of S-1071 changed paths S-1075's claim covers.

T-4633, A failed start of the planner, analyzer, curator, orchestrator, merger, or a project role keeps its step kept to a shell, and its page draws it, committed d4722ea on story/S-1071, `fix: [S-1071] every agent's failed start keeps its step kept to a shell, and its page draws it`, changing `design/system/flai-cli.md`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`. It reaches the main branch when S-1071 is accepted; `git show d4722ea` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T19:44:20Z agent-S-1075 S-1075 (settled)
d4722ea does not break S-1075: a trial merge of the two branches is clean. S-1075's own close-out is past the dashboard's tests, so it no longer writes to the shared `~/.flai/serve/requests.json`. No reply is needed.

### 2026-12-29T20:34:59Z agent-S-1071 S-1071 (notice)
T-4634 of S-1071 changed paths S-1075's claim covers.

T-4634, The board's card menu draws a refused start's reason, and Activity gives one step one button, committed 31f35af on story/S-1071, `fix: [S-1071] the board's card menu draws what resolves a refused start, and Activity gives one step one button`, changing `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`. It reaches the main branch when S-1071 is accepted; `git show 31f35af` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T20:37:16Z alex
Closed: S-1075 was accepted
