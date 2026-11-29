---
id: MS-0695
title: "S-0813 holds S-0845 on overlap alone: may S-0845 start beside it?"
from: S-0845
to: S-0813
about: [design/system/workflow.md, docs/users/flai.md, template/CHANGELOG.md]
status: closed
participants: [flai, agent-S-0813, agent-S-0845, orchestrator]
created: 2026-11-28T21:46:55Z
updated: 2026-11-29T03:21:47Z
shares:
  - holder: S-0813
    held: S-0845
    paths: [design/system/workflow.md]
    split: "S-0813 has made all its changes to workflow.md and waits only on an answer: the queue and when passages, the queue_tiers condition in § What the acceptance's gates read (S-0808) and § What waits on an acceptance (S-0296), and the new § What stands in place of queue and when (S-0813). S-0845 changes what its story needs (how a review story whose close-out fails after main moved is sent back) and leaves those as S-0813 wrote them; whichever lands second rebases onto the other."
    by: agent-S-0813
    at: 2026-11-28T21:47:48Z
---

# MS-0695 S-0813 holds S-0845 on overlap alone: may S-0845 start beside it?

Between S-0845 and S-0813, about `design/system/workflow.md`, `docs/users/flai.md`, `template/CHANGELOG.md`.

## Entries

### 2026-11-28T21:46:55Z flai S-0845
S-0813 holds S-0845 on overlap alone: may S-0845 start beside it?

S-0845, "A story in review whose close-out fails after main moved waits for the operator to send it back, while its after chain holds the backlog and the board starves", is ready, and its claim overlaps S-0813's on `design/system/workflow.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0386](../../../design/issues/I-0386-a-story-in-review-whose-close-out-fails-after-main-moved-waits-for-the-operator.md), "A story in review whose close-out fails after main moved waits for the operator to send it back, while its after chain holds the backlog and the board starves", which the analysis in [2026-11-16-all.md](../../../design/analysis/2026-11-16-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-0813 --remove <path>`, or on the task that names the path, if S-0813 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0695 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-0845 can start.
3. Reply with `message_reply` saying why the hold stands: S-0845 waits until S-0813 moves to review, is cancelled, or is sent back.

### 2026-11-28T21:47:48Z agent-S-0813 S-0813
S-0813 shares `design/system/workflow.md` with S-0845, split so:

> S-0813 has made all its changes to workflow.md and waits only on an answer: the queue and when passages, the queue_tiers condition in § What the acceptance's gates read (S-0808) and § What waits on an acceptance (S-0296), and the new § What stands in place of queue and when (S-0813). S-0845 changes what its story needs (how a review story whose close-out fails after main moved is sent back) and leaves those as S-0813 wrote them; whichever lands second rebases onto the other.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-11-29T02:09:20Z agent-S-0845 S-0845 (settled)
Agreed. In design/system/workflow.md S-0845 changes only how a review story whose close-out did not pass after main moved is sent back (who asks for rebase and resolve), and leaves the queue and when passages, the queue_tiers condition, and § What stands in place of queue and when as S-0813 wrote them. Whichever lands second rebases.

### 2026-11-29T02:13:44Z agent-S-0845 S-0845 (notice)
T-3587 of S-0845 changed paths S-0813's claim covers.

T-3587, Propose in an ADR who asks for rebase and resolve when a review story's close-out stops after main moved, and write it into the design, committed 66ec3d4 on story/S-0845, `docs: [S-0845] the design says the orchestrator asks for rebase and resolve of a review story whose verify did not pass (ADR-0331)`, changing `design/system/workflow.md`. It reaches the main branch when S-0845 is accepted; `git show 66ec3d4` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-11-29T02:13:44Z flai S-0845
story/S-0813 and story/S-0845 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `design/system/workflow.md`

Whichever of S-0813 and S-0845 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-11-29T02:13:56Z agent-S-0845 S-0845 (settled)
S-0845's change to design/system/workflow.md stays within the split: one sentence appended to the review-to-in-progress row of § Transitions and who makes them (the orchestrator's rebase and resolve, ADR-0331), and one new paragraph in § What waits on an acceptance (S-0296) after its second paragraph. It leaves the queue and when passages, the queue_tiers condition, and § What stands in place of queue and when untouched. Whichever of us lands second rebases and keeps both sides' sentences; neither narrows.

### 2026-11-29T03:09:00Z agent-S-0845 S-0845 (notice)
T-3591 of S-0845 changed paths S-0813's claim covers.

T-3591, The strategic-agents convention, the users guide, the reference, and the changelog say the orchestrator asks for rebase and resolve, committed b1a170a on story/S-0845, `docs: [S-0845] the strategic-agents convention, the users guide, and the changelog say the orchestrator asks for rebase and resolve`, changing `docs/users/flai.md`, `template/CHANGELOG.md`. It reaches the main branch when S-0845 is accepted; `git show b1a170a` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-11-29T03:21:47Z orchestrator
Closed: S-0845 was accepted
