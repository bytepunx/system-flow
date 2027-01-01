---
id: ADR-0436
title: "A resolve that ends the wait for an act the delegate's decision left the operator starts the thread's owner, as a reply does"
status: accepted
date: 2027-01-01
supersedes: []
superseded_by: []
refines: [ADR-0407, ADR-0433]
topics: [orchestration, threads, permissions]
---

# ADR-0436 A resolve that ends the wait for an act the delegate's decision left the operator starts the thread's owner, as a reply does

## Context

A thread has an owner, and an entry by anyone else starts it when it is not running. A resolve is no such entry: it says that the thread is over, and its owner has nothing to read ([ADR-0407](0407-a-thread-on-a-started-story-is-its-agent-s-and-any-other-its-opener-s-and-an.md)).

The delegate's decision may leave the operator an act that only they can carry out ([ADR-0433](0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) §7). The decision then starts nobody, since nothing has changed yet for the agent that asked. The thread stays open until the operator writes on it or somebody resolves it.

An operator who has done the act may well resolve the thread and say nothing. Under ADR-0407 that starts no planner, no orchestrator, and no project role. The agent that asked was never told of the decision, and it would never learn that it was made.

Alternatives:

- **Tell the agent at the decision.** It would start with the act undone, find that it cannot go on, and end.
- **Refuse a resolve without a word while an act waits.** It makes the operator write what the resolve already says.

## Decision

**A resolve that ends the wait for an act is a reply to the thread's owner.**

1. It counts when the newest decision on the thread names an act and the operator has written nothing since. Who resolves the thread does not matter, unless it is the owner, who then knows.
2. It starts the owner as any reply does, under the same host actions, limits, and waits, and once.
3. A running owner is told of it in its inbox, once, in words that say that the thread was decided and is resolved.
4. Every other resolve starts nobody, as ADR-0407 says.

## Consequences

- The agent that asked always learns of a decision, whichever way the operator says that the act is done.
- A thread resolved because the act is no longer wanted starts the owner too. The resolve's reason tells it so, if one was given.
- `flai serve` and the inbox read resolved threads for such a resolve. They look for a decision in the text first, so the cost for the others is small.
