---
id: ADR-0407
title: "A thread on a started story is its agent's and any other its opener's, and an entry by anyone else after the owner's last, but a resolve, a pending recommendation, or flai serve's notice, starts the owner when it is not running, a planner without the orchestrator"
status: accepted
date: 2026-12-29
supersedes: []
superseded_by: []
refines: [ADR-0181, ADR-0222]
topics: [threads, orchestration, cli]
---

# ADR-0407 A thread on a started story is its agent's and any other its opener's, and an entry by anyone else after the owner's last, but a resolve, a pending recommendation, or flai serve's notice, starts the owner when it is not running, a planner without the orchestrator

## Context

Whether a reply on a thread reaches an agent depends on who opened the thread and on who wrote the reply. Several rules each hold on their own, and none of them says who owns a thread.

- **A story's agent.** `resume` in `flai/internal/serve/agents_restart.go` starts a story's agent again only for what `answered` finds: the answer to the question its run ended on, or a message or conversation of its story. `awaitsAnswer` in `flai/internal/serve/agents_activity.go` counts a thread as the agent's question only when its last entry is the agent's, or when the agent opened it and a recommendation on it is pending ([ADR-0090](0090-a-thread-entry-is-marked-a-recommendation-in-its-heading-and-cites-its-source.md)). S-1061's `sendBackOnReplies` in `flai/internal/serve/thread_sendback.go` sends a story waiting for its acceptance back on the operator's reply alone, as `threads.OperatorReplies` finds it.
- **The inbox.** `inbox.Summarize` in `flai/internal/inbox/inbox.go` marks a thread on the agent's own story `awaiting: "you"` whenever its last entry is not the agent's, but for a thread the agent opened while a recommendation on it is pending ([ADR-0181](0181-a-thread-awaits-an-agent-only-when-the-agent-takes-part-in-it-or-it-is-on-the.md)).
- **The planner.** A planner is started again on its item only by the orchestrator, for a candidate that `flai plan --candidates` lists because one of the operator's names wrote on a thread under the item since its last run, and only when the orchestrator judges that the words ask for a change ([ADR-0222](0222-with-plan-backlog-epics-or-plan-backlog-stories-on-the-orchestrator-may-ask-the.md)).

[I-0515](../issues/I-0515-flai-serve-restarts-a-story-s-agent-that-ended-waiting-on-a-thread-its-planner.md) records the cost for a story's agent. S-1026's last task waited on TH-1563, which planner-S-1026 opened, and on which the orchestrator's recommendation awaited the operator. The story's agent wrote its narrative and ended with exit 0 at 2026-12-21T08:35:10Z. flai serve judged the run failed, since the thread was neither the agent's last word nor its own pending question. It started the agent again at 08:35:19Z, automatic restart 1 of 2, with nothing for it to do. The agent worked round it by writing its own recommendation on the thread, so that the last entry was its own. Its inbox had the same gap: it said the thread awaited the agent, though it awaited the operator's confirmation.

TH-1636 and TH-1655 show the cost for a planner. On TH-1636, planner-E-0045 proposed a plan for E-0045, and the orchestrator recommended accepting it on 2026-12-24. flai serve confirmed the recommendation on 2026-12-26T17:26:58Z, after `orchestration.permissions.confirm_after` ([ADR-0206](0206-flai-serve-confirms-an-orchestrator-recommendation-the-operator-left-unanswered.md)) with no answer from the operator. The confirmation is not the operator's entry, so `flai plan --candidates` did not list E-0045, and no planner was started. On 2026-12-28 the orchestrator opened TH-1655 to ask the operator to press Plan on E-0045, because the confirmed changes had not been made.

The operator asked on 2026-12-24 (conversation c-20261224T163455Z-f827cd, item 3; E-0045) that any reply on a thread wake the agent that owns it.

## Decision

**A thread on a started story is its agent's, any other thread is its opener's, and an entry by anyone else after the owner's last entry that is not a resolve, a pending recommendation, or a notice of flai serve's own starts the owner when it is not running; a planner is started so without the orchestrator's judgement.** This refines ADR-0181 and ADR-0222. The rest of each stands.

1. **Who owns a thread.**
   - The story's agent owns a thread on its story, on one of its tasks, or on its narrative, as `threads.StoryOf` finds the story ([ADR-0377](0377-a-thread-flai-moves-to-system-flow-yaml-names-its-story-a-thread-on-a-story-s.md)), whoever opened it, while the story is started: in progress or later.
   - A planner's thread on a story still in the backlog or ready has no story's agent yet. It is the planner's, the planner of that item, until the story starts.
   - Any other thread is its opener's: the orchestrator, the planner of the item, or a project role whose run opened it.
   - flai serve's own threads and the operator's own threads have no agent owner and wake no one.
2. **What counts as a reply to the owner.** A reply is an entry by anyone but the owner, written after the owner's last entry on the thread. These are no reply:
   - a resolve;
   - a pending recommendation, which awaits the operator (ADR-0090);
   - a notice of flai serve's own;
   - the owner's own entry.

   The confirmation flai serve writes after `orchestration.permissions.confirm_after` (ADR-0206) is a reply.
3. **What a reply does.** It starts the owner when the owner is not running, once per reply. It spends no automatic restart ([ADR-0108](0108-flai-serve-restarts-a-story-s-agent-that-ended-with-its-story-in-progress-up-to.md)).
   - **The story's agent** is started in its last run's session, told the thread, or in a new session told the thread when its last run has none. It is started while its story is in progress. A story waiting for its acceptance goes back first, as S-1061's send-back does, on the operator's reply alone; a reply by another on such a story starts no one until the story is back in progress, and its agent finds it in its first `inbox` then.
   - **The orchestrator** is started with the reason `thread:TH-nnnn`.
   - **The planner** is started on its item, as an orchestrator's planner run for a thread is started (S-0524), behind the `plan` host action. It waits `orchestration.coalesce` after the reply, and starts only if the thread is still open then. Several replies in that time start one run.
   - **A project role** is started by its trigger.

   A running owner learns of the reply from `wait_for_events` and `inbox`, as a change of kind `thread`.
4. **What starts no one.**
   - A thread on a story that is done, cancelled, or archived.
   - A story's agent the operator stopped, and a story with a block that an agent or the operator wrote.
   - An owner whose host action, or whose agent block ([ADR-0372](0372-an-agent-names-a-project-harness-by-its-name-an-adapter-type-still-resolving.md) §4), turns it off. flai serve logs it with the reason.
   - An owner that cannot be started, as when its harness is missing or a usage limit holds it. The thread stays awaiting it, and flai serve logs why.
5. **A story's agent waiting on the operator is asked.** A story's agent that ends with exit 0 while a pending recommendation on any open thread on its story awaits the operator is judged `asked`, not `failed` (I-0515). A crash is still a failure, as [ADR-0347](0347-a-story-s-own-task-done-notice-makes-its-conversation-await-no-reply-on-that.md) §2 judges it.
6. **What this refines.**
   - **ADR-0181.** A pending recommendation on a thread on the story awaits the operator, not the story's agent, whoever opened the thread. ADR-0181 kept that rule for the thread's opener alone.
   - **ADR-0222.** The planner is started on a reply to its own thread without the orchestrator's judgement. This sets aside, for a planner's own threads, ADR-0222 §4's bound that a planner run starts only through the orchestrator's judgement, and its rejected alternative of starting the planner without the orchestrator. The orchestrator still judges the operator's entries on other threads under the item, as ADR-0222 says.

## Consequences

- A story's agent waiting on the operator's confirmation of a planner's thread ends asked, and no automatic restart is spent on it. I-0515's instance would not have restarted.
- The inbox no longer tells a story's agent that a thread awaits it while a recommendation on it awaits the operator.
- A confirmation by flai serve on a planner's thread starts the planner, as the operator's confirmation would. TH-1636's confirmation would have reached planner-E-0045 without TH-1655.
- A planner run follows each reply to a planner's thread, behind the `plan` host action, and one run covers the replies within `orchestration.coalesce`. A reply that asks for no change costs a planner run, which ADR-0222 spent only on the orchestrator's judgement.
- A story's agent is started for a reply by anyone on any thread on its story, not only for the answer to its own question.
- A story waiting for acceptance still goes back on the operator's reply alone, as S-1061 decided, so the orchestrator's entries on a story in review, such as its acceptance pass's, send nothing back.
- flai serve's threads and the operator's own threads start nothing, as before.

## Alternatives considered

- **Leave the planner to the orchestrator's judgement.** Rejected: a confirmation by flai serve never reached the planner that way. TH-1636's confirmation waited two days, and the orchestrator had to ask the operator on TH-1655 to press Plan.
- **Wake only on the operator's entries.** Rejected: flai serve's confirmation and the orchestrator's or another agent's answer would still reach no one, which is the planner's case on TH-1636.
- **Wake on every entry, pending recommendations included.** Rejected: a pending recommendation awaits the operator, so a woken owner would find nothing to do. That is I-0515's wasted restart.
- **Judge threads on a story by their opener rather than by the story.** Rejected: a planner's or the orchestrator's thread on a story in progress would wake the planner or the orchestrator, while the story's agent, which carries out the answer, would sleep. That is the gap I-0515 records.
