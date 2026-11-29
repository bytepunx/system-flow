---
id: ADR-0329
title: "A passed close-out or rebase-and-resolve job of a story still in review starts the orchestrator: verified joins the trigger events, under the condition passed-in-review"
status: accepted
date: 2026-11-29
supersedes: []
superseded_by: []
refines: [ADR-0209, ADR-0211]
topics: [orchestration, review, flai, cli]
---

# ADR-0329 A passed close-out or rebase-and-resolve job of a story still in review starts the orchestrator: verified joins the trigger events, under the condition passed-in-review

## Context

[I-0413](../issues/I-0413-a-story-in-review-whose-close-out-or-resolve-job-passed-is-not-a-reason-that.md): S-0839 and S-0843 waited six days in review with passing verdicts. S-0839's close-out passed, and later S-0843's rebase-and-resolve job passed, while each story stayed in review. Nothing started the orchestrator for them. Its later runs that day acted on their own reasons and ended, as [ADR-0209](0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md) has them, and the stories waited for the operator.

The orchestrator's convention tells it, when its `verify` call starts a job, to leave the story for a later run, which reads the verdict. No event starts that run. Both jobs already append a `verified` event to `.flai-cache/events.jsonl` when they end, with the job, the commit, the verdict, the step it stopped at, and its duration. So does a request `flai serve` answers from the verify record, with `recorded` true, and a job its restart interrupted, with the verdict `interrupted`. The orchestrator works on no story, so its inbox gets every one of them. But `verified` is not among the events a role file may name ([ADR-0211](0211-the-orchestrator-s-trigger-vocabulary-gains-the-events-moved-thread-planned.md) §1), `flai serve`'s reason queue matches nothing to it, and `prime` maps no such reason to a form.

## Decision

**A passed close-out or rebase-and-resolve job of a story still in review is a reason that starts the orchestrator: `verified` joins the trigger events, the condition `passed-in-review` qualifies it, and the orchestrator's role file and `flai serve`'s built-in triggers name `{event: verified, when: passed-in-review}`.** This refines ADR-0211 §1 and §3 and ADR-0209 §1; the rest of each stands.

1. **The event.** `roles.Events` gains `verified`: a job `flai serve` ran for a story ended, or a request for one was answered from the verify record. Its fields are the story, `to` the verdict, and `job`, `commit`, `verdict`, `stopped_at`, `duration`, and `recorded`. It is kept in `events.jsonl`, where `flai serve` writes it already.

2. **The condition.** `passed-in-review` qualifies `{event: verified}` and holds when the verdict is `passed`, `recorded` is not `true`, so that a job ran, and the story is, when `flai serve` looks, in a state of the workflow's waiting kind, `review` on the baseline. `flai check` reports `roles.file` for it on any other event.

3. **The trigger.** The orchestrator's role file, in the template, in flai's baseline, and in the project, and `flai serve`'s built-in triggers gain `{event: verified, when: passed-in-review}`, after `{event: moved, when: {to: review}}`.

4. **The reason.** A matched event is the reason `review:S-nnnn`, primed as a review's story and its last verify result, as a move to review is.

5. **What is left out.** A verdict answered from the record: the orchestrator's own `verify` call answers from the record, and on a story it cannot accept it would start itself again, in a loop. A `failed`, `stopped`, or `interrupted` verdict: the story's agent or the operator acts on it. A story no longer in review: an in-progress story's close-out is followed by its own move to review, which is a reason already.

6. **Coalescing and the queue stay.** `orchestration.coalesce` and the queue's dedupe by kind, ID, and `to` are as they were. A story's move to review and its verified event in one window are two reasons of one run, both primed `review:S-nnnn`, which the harness gives once.

## Consequences

- A story whose close-out or rebase-and-resolve job passes in review starts an orchestrator run, which can accept it, within one coalescing window. The convention's "later run" has an event that starts it.
- The orchestrator's `verify` call that starts a job starts the run that reads its verdict. The run after reads a passed record at the branch's head; a further `verify` call is answered from the record, which starts nothing.
- A state's job that passes, on a state of the waiting kind a project's workflow adds between review and done, holds the condition too: the story is ready to leave that state.
- A story's agent sees `verified` in `wait_for_events` and `inbox` as before; only the orchestrator's trigger names it.
- `flai check` accepts the new entry in `orchestrator.md`, and an older flai reports it as `roles.file` until it is upgraded.

## Alternatives considered

- **Every `verified` event, or every pass.** A recorded answer to the orchestrator's own call would start it again on a story it cannot accept, in a loop; a failure is the story agent's to act on.
- **A new event for a job's end in review.** `verified` already says it, with the verdict and whether a job ran; a condition narrows it, as `{to: review}` narrows `moved`.
- **A reason of its own, `verified:S-nnnn`.** The run does what a move to review asks, reads the last result and accepts; a second form would prime the same pack under another name.
- **Leave it to `orchestration.schedule`.** It is unset by default, and a schedule acts late on what an event already reports.
