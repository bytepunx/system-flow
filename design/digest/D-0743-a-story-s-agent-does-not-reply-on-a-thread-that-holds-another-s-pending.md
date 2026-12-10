---
id: D-0743
title: "A story's agent does not reply on a thread that holds another's pending recommendation to the operator, since a plain reply from anyone but the opener marks it answered and the recommendation can no longer be confirmed; it asks on a thread of its own"
kind: decision
sources: [S-0917, TH-1419, TH-1433]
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

Sources: S-0917's narrative, § Decisions; TH-1419; TH-1433.
