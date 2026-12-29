---
id: ADR-0405
title: "Before every move to review, a story's agent has its verifier review the diff at the branch head against each acceptance criterion, unticks each criterion the review finds unmet, and never ticks a criterion met only in part"
status: accepted
date: 2026-12-29
supersedes: []
superseded_by: []
refines: [ADR-0110]
topics: [acceptance, workflow, testing, conventions]
---

# ADR-0405 Before every move to review, a story's agent has its verifier review the diff at the branch head against each acceptance criterion, unticks each criterion the review finds unmet, and never ticks a criterion met only in part

## Context

[ADR-0110](0110-a-story-s-agent-runs-the-close-out-which-runs-flai-verify-itself-before-review.md) item 3 has the story's agent start a verifier only when the review pays, as when the diff is too large to read in its own context, and review the diff itself otherwise. It rejected "Always have a verifier review before review": for a small story the agent has already checked each task against its criteria, so a second reading adds a sub-agent's start and little else.

That second reading would have caught two gaps. S-1032's and S-1033's agents each ticked a criterion that was not met, S-1033's although it had filed I-0531 for the part that was missing. The orchestrator's verifier found both only in review (TH-1623, TH-1624), and both stories were accepted with the gaps. They were two of the 21 stories through the validating lane since 2026-12-18, and each cost a story of rework.

A verifier run reads the diff and the criteria, not the suite, so it costs far less than a story. [ADR-0404](0404-an-agent-s-tick-of-a-criterion-carries-evidence-the-commit-the-files-and-the.md) has each tick carry its evidence, the commit, the files, and the test, but the evidence shows what the agent claims, not that the claim is true. The operator asked on 2026-12-24 that agents never tick a criterion that is not met. TH-1636 confirmed the trade, with an ADR that amends ADR-0110.

## Decision

**Before every move to review, a story's agent has its verifier review the diff at the branch head against each acceptance criterion, unticks each criterion the review finds unmet, and never ticks a criterion met only in part.** This amends ADR-0110 item 3 and reverses its rejected alternative "Always have a verifier review before review". The rest of ADR-0110 stands.

1. **The review.** Before every move to review, once the close-out has passed, at the head it passed at, the story's agent hands its verifier the diff `main...story/S-nnnn` and each criterion. The verifier names for each criterion the files that meet it, or what is missing, as the orchestrator's verifier does ([ADR-0093](0093-with-accept-reviews-on-the-orchestrator-accepts-a-story-in-review-through-flai.md), ADR-0110 item 4).
2. **An unmet criterion is unticked.** The agent unticks each criterion the review finds unmet. The untick drops its evidence, as ADR-0404 §1 says. The agent then fixes it, or asks the operator to waive it with `thread_open` and `operator_only`.
3. **The verifier's files are the evidence.** When the agent ticks a criterion again at the head, it gives the files the verifier names for it as its evidence, as ADR-0404 §6 has it.
4. **A part is never ticked.** A criterion met only in part is never ticked. The agent works the rest, or asks the operator to waive the part with `thread_open` and `operator_only`, naming it. An issue filed for part of a criterion does not meet that part. The verifier reports a criterion met in part as not met, and names the part.
5. **A fix starts again.** A fix after the review costs a commit, a new close-out, and a review at the new head.
6. **A formula's instance needs no review.** Its steps are flai commands, scripts, or roles, and it has no diff to review.
7. **Without a verifier the agent reviews.** An agent whose harness has no sub-agents, or whose project has turned its verifier off (`agent.roles.verify.enabled` false), checks each criterion against the diff itself, in the same way.
8. **Where it is said.** `work-management.md` and `delegation.md` and their template copies, the verifier's definition (`.claude/agents/verifier.md` and its template copy), the story agent's prompt in `flai/internal/harness`, `design/system/workflow.md`, `design/system/agent-context.md`, `docs/users/flai.md`, and `docs/users/flaiover.md` say the same.

## Consequences

- One verifier run per move to review, small stories included. A story that goes back to review after a fix costs one more.
- A run costs a sub-agent's start and its reading of the diff and the criteria. It runs no suite, so it costs far less than a story of rework.
- A criterion ticked at review has been read against the diff by a second reader, at the commit the story goes to review at.
- The agent waits for the review before it moves the story, after the close-out.
- ADR-0110's other items are unchanged: the close-out is the agent's, and the verifier reads `flai verify S-nnnn --last` and runs no suite.
- The orchestrator's own verifier under `accept_reviews` is unchanged. It still reviews the story in review, and now finds fewer gaps there.

## Alternatives considered

- **Keep ADR-0110's "when it pays".** S-1032 and S-1033 show what it misses: a small diff the agent believes it has checked.
- **Have flai enforce it, for example by refusing the move without a recorded verifier run.** Not chosen now. The tick's evidence (ADR-0404) is the record, and the move already refuses evidence that no longer holds at the head.
- **The agent reviews its own diff more carefully.** It was already told to, and missed both.
