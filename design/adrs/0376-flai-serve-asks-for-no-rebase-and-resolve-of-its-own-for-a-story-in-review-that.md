---
id: ADR-0376
title: "flai serve asks for no rebase and resolve of its own for a story in review that a thread on it or one of its tasks holds, and asks once at main's head then when the thread is resolved"
status: accepted
date: 2026-12-14
supersedes: []
superseded_by: []
refines: [ADR-0338]
---

# ADR-0376 flai serve asks for no rebase and resolve of its own for a story in review that a thread on it or one of its tasks holds, and asks once at main's head then when the thread is resolved

## Context

[ADR-0338](0338-flai-serve-asks-for-rebase-and-resolve-on-its-own-for-each-story-in-review.md) §1 has flai serve ask for a rebase and resolve on its own for each story in review whose branch is behind main, once per story per main head. Its skip list names a job running, a request waiting or held, the merge queue's hold, a missing worktree, a rebase waiting, and an upgrade's hold. It names no thread.

[I-0474](../issues/I-0474-flai-serve-asks-for-rebase-and-resolve-of-a-story-in-review-that-an-open-thread.md): on 2026-12-11 S-0940 waited in review on the operator's answer on TH-1445, its cost of delay figure. Meanwhile main moved six times, and flai serve asked six resolve jobs, each of which passed and left the story in review: about 1h45m of close-out time, integration tier and all, on one core each. None of them brought the acceptance nearer. Only the operator's answer did, and after it the story needed one resolve at main's head then.

The orchestrator's own request already refuses such a story: under [ADR-0331](0331-under-accept-reviews-the-orchestrator-asks-flai-serve-for-rebase-and-resolve-of.md) §2 a story held by an open thread stays the operator's. flai serve's own request did not agree with it.

## Decision

flai serve asks for no rebase and resolve of its own for a story in review that a thread on it or one of its tasks holds, and asks once at main's head then when the thread is resolved.

1. **The skip.** `lookBehind` skips a story in review while a thread on it or one of its tasks is open or answered, not resolved. It judges this by the rule the acceptance preview's step 4 uses for its `thread_open` and `own_thread_open` blockers, through one function both call, so the two cannot drift. A thread the orchestrator opened and alone wrote on holds the story too, as it holds the acceptance.
2. **A thread that cannot be read** skips the story and logs a warning, as a branch git cannot compare does.
3. **No head is recorded.** The skip leaves the head the story was last asked at as it was. So the first look after the thread is resolved asks once, at main's head then, when the branch is still behind it.
4. **What stays.** The operator's Rebase and resolve button, `flai accept --resolve`, and the orchestrator's `resolve` are unchanged: the operator may still ask for a story a thread holds. The skip journals nothing.

This refines ADR-0338 §1, whose skip list gains a story a thread holds.

## Consequences

- A story waiting on the operator's answer runs no close-out at each acceptance meanwhile. Once the thread is resolved it is rebased once, at the head it will be accepted at.
- A story whose thread is answered but not resolved waits too, as the acceptance does. The thread's resolve, by the operator or the orchestrator, starts its rebase.
- The verify pass reads the threads of each story in review behind main every 30 seconds. The threads are kept parsed between calls, so the cost is small beside a git comparison.
- A story held by something else that a rebase does not settle, such as an unticked criterion, is still asked for. Those holds end without the operator's word less often, and a passing job at least keeps the story ready to accept.

## Alternatives considered

- **Skip on every acceptance blocker.** It would also skip `verify_behind_main` and `dirty_main`: the first is what a resolve settles, and the second does not depend on the story. The preview also costs a git diff per story per look.
- **Journal each skip.** It would write a line for each held story every 30 seconds, and say nothing the board does not show already.
- **Ask, but leave the tiers to the record.** The jobs then run the cheap steps only when main's paths select no tier, which is what S-0905's seven jobs did. S-0940's six ran the integration tier because main's paths selected it, and would again.
