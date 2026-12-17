---
id: D-0743
title: "A story's agent does not reply on a thread that holds another's pending recommendation to the operator, since a plain reply from anyone but the opener marks it answered and the recommendation can no longer be confirmed; it asks on a thread of its own"
kind: decision
sources: [S-0917, TH-1419, TH-1433, S-0978, TH-1499, TH-1500]
topics: [flai, all]
paths: [flai/internal/threads/threads.go]
date: 2026-12-10
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0743 A story's agent does not reply on a thread that holds another's pending recommendation to the operator, since a plain reply from anyone but the opener marks it answered and the recommendation can no longer be confirmed; it asks on a thread of its own

S-0917's agent needed the answer its planner had asked for on TH-1419, where the orchestrator's recommendation awaited the operator. Its narrative's Decisions (`wip/archive/agents/S-0917.md`) say why it kept off that thread:

> I did not reply on TH-1419. The planner opened it, so my reply would mark it answered and drop the orchestrator's recommendation that awaits the operator.

It opened TH-1433 for the same question, naming TH-1419 and saying that answering on either is enough.

Both effects are in `flai/internal/threads/threads.go`. A plain reply from anyone but the opener sets the status to `answered` ([ADR-0090](../adrs/0090-a-thread-entry-is-marked-a-recommendation-in-its-heading-and-cites-its-source.md) § Decision, point 3). `PendingRecommendation` takes the newest entry that is not the opener's, and finds nothing pending when that entry is not a recommendation. So the operator has nothing left to confirm.

The thread's opener may add an entry: its own entries are passed over, and the recommendation stays pending.

A thread of the agent's own has one cost. Its session waits on that thread alone, so the operator's confirmation on TH-1419 did not start S-0917's agent. The operator confirmed TH-1433 as well, six minutes later.

S-0978's agent met the same case. Its planner's question on TH-1499 held the orchestrator's recommendation, so the agent asked the same three choices on TH-1500, a thread of its own, and said why there: "`flai serve` starts me again only for an answer on a thread I opened." The operator answered TH-1499 first, which did not start the agent. They confirmed TH-1500 two minutes later, and that did. The orchestrator had pointed them to it on TH-1499, since it may not confirm its own recommendation. So the agent's thread asks for the confirmation on that thread, and the reply on the planner's thread names the one still to confirm.

Sources: S-0917's narrative, § Decisions; TH-1419; TH-1433; S-0978's narrative, § Decisions; TH-1499; TH-1500.
