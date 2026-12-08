---
id: ADR-0345
title: "flai serve confirms no recommendation on a thread whose opener marked it for the operator alone, and the orchestrator marks for the operator alone a recommendation whose act only the operator can carry out"
status: proposed
date: 2026-12-08
supersedes: []
superseded_by: []
refines: [ADR-0206]
---

# ADR-0345 flai serve confirms no recommendation on a thread whose opener marked it for the operator alone, and the orchestrator marks for the operator alone a recommendation whose act only the operator can carry out

## Context

[I-0441](../issues/I-0441-flai-serve-confirms-after-confirm-after-a-recommendation-whose-action-only-the.md) records TH-1349. agent-S-0864 asked the operator to set `analysis.agent` back to `claude-code` in `system-flow.yaml`, an edit only the operator makes. The orchestrator recommended it and wrote "I change no files". It did not mark the recommendation for the operator alone, because [ADR-0206](0206-flai-serve-confirms-an-orchestrator-recommendation-the-operator-left-unanswered.md) item 4 keeps that mark for money and host changes. After 48 hours `flai serve` confirmed it, started the story's agent again, and the step failed the same way, since nothing had changed. TH-1350 then waited 14 hours more for the operator.

A confirmation by `flai serve` stands in for the operator's word, not the operator's act. Two agents can tell that an answer is an act only the operator can carry out: the agent that asks, which knows what it needs, and the orchestrator, which recommends. ADR-0206 lets only the second say so, and only for money and host changes.

## Decision

**A story's agent or a planner may open a thread marked for the operator alone, and `flai serve` never confirms a recommendation on such a thread; the orchestrator's operator-alone mark covers, beside money and host changes, any recommendation whose act only the operator can carry out.** This refines ADR-0206; the rest of it stands.

1. **The opener's mark.** `flai thread new --operator-only` and the MCP tool `thread_open` with `operator_only` write the paragraph `For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.` at the end of the opening entry. The mark is the opener's: it is read from the thread's first entry only. A flai older than this reads the paragraph as text and the thread as unmarked.
2. **When the opener marks.** An agent marks a question whose answer is an act only the operator can carry out: an edit of a setting that is the operator's, such as a manifest key an agent may not write, a host setting, a settings page, a login, a purchase, or anything outside the repository. It does not mark a question that asks for a decision an agent then carries out.
3. **What is confirmed.** ADR-0206 item 3 gains one condition: the thread's opening entry is not marked for the operator alone. `dueConfirmation` in `flai/internal/serve/confirm.go` passes over such a thread, and `threads.ConfirmByTimeout` refuses it, naming the mark.
4. **The orchestrator's mark, widened.** ADR-0206 item 4's mark, `thread_reply`'s `operator_only` or `flai thread reply --recommend --operator-only`, now covers a recommendation whose act only the operator can carry out, beside money and host changes. The orchestrator's role file, the strategic-agents convention, and the template say so. The mark's paragraph is unchanged.
5. **The operator's own confirmation is unchanged.** The operator confirms a recommendation on a marked thread with `flai thread confirm` or on the dashboard, as on any other.

## Consequences

- A question only the operator can carry out no longer has its agent started again with nothing changed after `confirm_after`; the story waits on the operator, and `flai serve`'s reminders (ADR-0205) still reach them.
- The agent that knows the answer is the operator's act makes the call, and flai enforces it; the orchestrator's widened mark covers a thread opened without the mark.
- Neither mark changes anything while `orchestration.permissions.confirm_after` is unset.
- An agent that marks a question it should not leaves its story waiting for the operator; the mark costs a wait, never a wrong act.

## Alternatives considered

- **Only the orchestrator's mark, widened.** Rejected: it rests on the same judgement that missed TH-1349.
- **Only the opener's mark.** Rejected: a thread opened without the mark, by an older agent or an agent that did not judge it, stays uncovered.
- **Telling an operator's act from the words.** Rejected as brittle, as ADR-0206 rejected it for money and host changes.
- **Never confirming on a planner's or a story's agent's thread.** Rejected: it would undo ADR-0206 for the decisions it was made for.
