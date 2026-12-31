---
id: D-0743
title: "A story's agent does not reply on a thread that holds another's pending recommendation to the operator, since a plain reply from anyone but the opener marks it answered and the recommendation can no longer be confirmed; it asks on a thread of its own"
kind: decision
sources: [S-0917, TH-1419, TH-1433, S-0978, TH-1499, TH-1500, S-1026, TH-1563, I-0515, S-1063, S-1090, TH-1757, S-1101, TH-1779, S-1100, TH-1778]
topics: [flai, all, threads]
paths: [flai/internal/threads/threads.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_launch.go]
date: 2026-12-10
status: active
absorbed_by: ""
asked_again: []
cited: [S-1090, S-1095, S-1098, S-1100, S-1114]
---

# D-0743 A story's agent does not reply on a thread that holds another's pending recommendation to the operator, since a plain reply from anyone but the opener marks it answered and the recommendation can no longer be confirmed; it asks on a thread of its own

Since S-1063 (flai 1.136.14) the agent needs neither a reply nor a thread of its own when a pending recommendation already covers its question: it writes its narrative and ends. The run is judged `asked`, and the operator's confirmation, or `flai serve`'s after `confirm_after`, starts it again ([ADR-0407](../adrs/0407-a-thread-on-a-started-story-is-its-agent-s-and-any-other-its-opener-s-and-an.md) §3 and §5). It still does not reply there, for the reason below. It opens a thread only for a question the pending one does not ask.

S-1090's agent is a case since S-1063. Its planner's question on TH-1757 held the orchestrator's recommendation. The agent wrote no entry there, opened no thread, started no task, and ended. The operator confirmed the recommendation, and the agent went on in the same story. From its Decisions (`wip/archive/agents/S-1090.md`):

> No reply on TH-1757 and no thread of my own: a plain reply would drop the orchestrator's pending recommendation, and that recommendation covers the whole question (D-0743, ADR-0407).

S-1101's agent did the same on TH-1779, from its Decisions (`wip/archive/agents/S-1101.md`): "one from an agent that did not open it would mark it answered over the recommendation the operator is to confirm." It built the recommended solution meanwhile (D-0821). Once the operator had confirmed, nothing was pending there, so it replied on TH-1779 itself: it named the one difference from the plan and asked for the thread to be resolved, which the orchestrator did.

S-1100's agent kept off TH-1778 the same way, from its Decisions (`wip/archive/agents/S-1100.md`): "No reply on TH-1778, so that its pending recommendation can still be confirmed (D-0743)." The operator confirmed it the next day.

The cases before S-1063 show why.

S-0917's agent needed the answer its planner had asked for on TH-1419, where the orchestrator's recommendation awaited the operator. Its narrative's Decisions (`wip/archive/agents/S-0917.md`) say why it kept off that thread:

> I did not reply on TH-1419. The planner opened it, so my reply would mark it answered and drop the orchestrator's recommendation that awaits the operator.

It opened TH-1433 for the same question, naming TH-1419 and saying that answering on either is enough.

Both effects are in `flai/internal/threads/threads.go`. A plain reply from anyone but the opener sets the status to `answered` ([ADR-0090](../adrs/0090-a-thread-entry-is-marked-a-recommendation-in-its-heading-and-cites-its-source.md) § Decision, point 3). `PendingRecommendation` takes the newest entry that is not the opener's, and finds nothing pending when that entry is not a recommendation. So the operator has nothing left to confirm.

The thread's opener may add an entry: its own entries are passed over, and the recommendation stays pending.

A thread of the agent's own has one cost. Its session waits on that thread alone, so the operator's confirmation on TH-1419 did not start S-0917's agent. The operator confirmed TH-1433 as well, six minutes later.

S-0978's agent met the same case. Its planner's question on TH-1499 held the orchestrator's recommendation, so the agent asked the same three choices on TH-1500, a thread of its own, and said why there: "`flai serve` starts me again only for an answer on a thread I opened." The operator answered TH-1499 first, which did not start the agent. They confirmed TH-1500 two minutes later, and that did. The orchestrator had pointed them to it on TH-1499, since it may not confirm its own recommendation. So the agent's thread asks for the confirmation on that thread, and the reply on the planner's thread names the one still to confirm.

S-1026's agent took a second way on TH-1563, which its planner had opened and on which the orchestrator's recommendation awaited the operator. It added a recommendation of its own there, saying the same and marked for the operator alone as the question was. A recommendation leaves the thread's status as it was, and the newest one is the one the operator confirms. Its narrative says why: "so the operator has one question to answer and flai serve sees this agent as waiting (I-0515)." The operator confirmed it, and flai serve started the agent again within a second.

That second way was a workaround. Before S-1063, `awaitsAnswer` in `flai/internal/serve/agents_activity.go` counted a thread as the agent's question only when its last entry was the agent's, or when the agent opened it and a recommendation was pending. An agent that wrote nothing and ended was judged failed and started again with nothing to do. S-1063 closed that as [I-0515](../issues/I-0515-flai-serve-restarts-a-story-s-agent-that-ended-waiting-on-a-thread-its-planner.md):

- A clean end, or one whose exit nobody saw, while a recommendation is pending on any open thread on the story is `asked`, whoever opened the thread, and spends no automatic restart (`judgeIn`, `pendingRecommendationOn`). A crash is still a failure.
- A planner's thread with nothing recommended on it is not such a question. An agent that waits on one asks on a thread of its own.
- A reply on any thread on a story in progress starts its agent, so the answer to a planner's thread alone, as on TH-1499, now reaches it.

Sources: S-0917's narrative, § Decisions; TH-1419; TH-1433; S-0978's narrative, § Decisions; TH-1499; TH-1500; S-1026's narrative, `wip/archive/agents/S-1026.md` § Decisions; TH-1563; I-0515; S-1063's narrative, `wip/archive/agents/S-1063.md` § Decisions; S-1090's narrative, § Decisions; TH-1757; S-1101's narrative, § Decisions; TH-1779; S-1100's narrative, § Decisions; TH-1778.
