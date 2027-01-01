---
id: ADR-0435
title: "A thread's wait goes on past the delegate's leave, and past a decision whose act only the operator can carry out until they write or the thread is resolved"
status: accepted
date: 2027-01-01
supersedes: []
superseded_by: []
refines: [ADR-0091, ADR-0433]
topics: [orchestration, threads, permissions]
---

# ADR-0435 A thread's wait goes on past the delegate's leave, and past a decision whose act only the operator can carry out until they write or the thread is resolved

## Context

`flai stats` measures how long a story's agent waited on a thread. The wait ends at the first later entry by another author that is not a recommendation ([ADR-0091](0091-a-recommendation-ends-no-thread-wait-and-flai-stats-reports-the-waits-the.md)).

[ADR-0433](0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) gives the delegate two kinds of entry that leave the operator with something to do:

- **A leave.** The delegate says that it does not decide the thread, and why: it needs a credential, it is about the delegate itself, or its class is off.
- **A decision with an act.** The delegate decides, and names an act that only the operator can carry out, such as a purchase or a login.

Neither answers the agent that asked. Under ADR-0091's rule each would still end the wait, since it is another author's entry and no recommendation. The delegate writes within minutes, so the threads that wait longest on the operator would read as answered within minutes. ADR-0433 does not say how this metric reads the two. `design/system/metrics.md` is the contract between `flai stats` and the dashboard, and changes only with an ADR.

## Decision

A thread's wait goes on while the operator still has to answer or to act.

1. **A leave ends no wait**, as a recommendation ends none. The wait runs on to the next entry that ends one.
2. **A decision with an act does not end the wait.** The wait ends at the operator's next entry, or when the thread is resolved, whoever resolves it. An entry in between by the agent that asked, another agent, or flai does not end it. The operator is whoever `flai` takes an operator's answer from on that thread: the manifest's owner or the story's.
3. **The operator is then the one awaited.** `awaited` is the author of the operator's entry. When someone else resolves the thread, it is the manifest's owner, or the story's owner when the manifest names none.
4. **Everything else ends a wait as before.** That covers a decision that names no act, the operator's answer or confirmation, and a confirmation by timeout. A recommendation still ends none.

Who ended a wait is read from the entry that ended it, as ADR-0091 and ADR-0206 say.

## Consequences

- The time the operator takes to answer a thread the delegate left, or to carry out an act, shows in `flai stats` and on the dashboard, in the fields that are there already.
- A thread with no leave and no act gives the same figures as before.
- A wait for an act includes the time before the decision. The agent waited through both, and one thread has one wait.
- An act that the operator carries out without writing on the thread, and without the thread being resolved, keeps the wait open.
- When the orchestrator resolves a thread whose act waited, the wait counts among those the orchestrator ended, and `awaited` still names the operator.

## Alternatives considered

- **End the wait at the delegate's entry, as at any other author's.** The figure would be lowest on exactly the threads that wait longest on the operator.
- **End the wait at the decision, and report the time to the act in a field of its own.** The agent cannot go on until the act is done, so its wait would be understated. The dashboard would need a second figure to show the whole.
- **End the wait for an act at the next entry by anyone.** A follow-up question by the agent, or a notice by flai, would read as the act carried out.
- **Leave such threads out of the metric.** The longest waits would disappear from the list that is there to show them.
