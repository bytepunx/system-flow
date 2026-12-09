---
id: ADR-0350
title: "The condition awaits-orchestrator holds for a thread that awaits the operator only when its newest entry is by a story's agent or a planner, so the starved board's thread and flai serve's other notices start no orchestrator run"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
refines: [ADR-0211, ADR-0285]
topics: [cli, orchestration, threads]
---

# ADR-0350 The condition awaits-orchestrator holds for a thread that awaits the operator only when its newest entry is by a story's agent or a planner, so the starved board's thread and flai serve's other notices start no orchestrator run

## Context

[I-0445](../issues/I-0445-each-entry-flai-serve-writes-on-the-starved-board-s-thread-starts-the.md), from the [analysis of 2026-12-07](../analysis/2026-12-07-all.md), records eleven orchestrator runs between 2026-12-02T20:30:54Z and 2026-12-07T06:01:26Z whose one reason was "thread TH-1353 awaits the operator: The board is starved", or the same for TH-1361. Each started about 30 seconds after `flai serve` wrote an entry on the thread. `wip/agents/orchestrator.md` holds 23 entries that name either thread, each saying no action was taken, at 0.04 to 0.26 USD each, estimated. The first, of 2026-12-02T20:31:11Z, reads: "TH-1353 (board starved): no action. Last entry is flai serve's notice, so not mine to answer."

The cause is in two rules that each hold on their own.

- [ADR-0211](0211-the-orchestrator-s-trigger-vocabulary-gains-the-events-moved-thread-planned.md) §3 says `awaits-orchestrator` holds when "the thread awaits the orchestrator or the operator". `roles` checks only whom the thread awaits (`flai/internal/roles/conditions.go`), as `occurrenceOf` in `flai/internal/serve/orchestrate_reasons.go` reads it from the event's `awaits` field. So every entry that leaves a thread awaiting the operator is a reason, whoever wrote it.
- [ADR-0285](0285-when-nothing-can-be-made-ready-flai-serve-opens-one-thread-to-the-operator-on.md) §6 says the orchestrator leaves the starved board's thread alone, and `answer_threads` passes over threads whose last entry is by neither a story's agent nor a planner. And the thread opens only when `flai promote --candidates` lists no candidate, so a run it starts has nothing to plan or promote either.

So each entry on the thread starts a run that, by its own rules, can do nothing. The same holds for every other notice `flai serve` writes to the operator, and for a thread whose newest entry is the orchestrator's own pending recommendation.

## Decision

**The condition `awaits-orchestrator` holds for a thread that awaits the operator only when the thread's newest entry is by a story's agent or a planner, so the starved board's thread and `flai serve`'s other notices start no orchestrator run.** This refines ADR-0211 §3 and ADR-0285 §6. The rest of each stands.

1. **A thread that awaits the orchestrator.** `awaits-orchestrator` holds for it, as before.
2. **A thread that awaits the operator.** `awaits-orchestrator` holds only when its newest entry is by a story's agent, `agent-S-nnnn`, or by a planner, as `workitem.IsPlanner` tells (`planner-…`). These are the authors whose threads the orchestrator may answer under `answer_threads`.
3. **Every other author.** A thread whose newest entry is by `flai serve`, by the orchestrator, or by anyone else starts no run, though it awaits the operator. `flai serve`'s entries include the starved board's thread and its other notices: the forge, upgrades, the merge queue's preflight, verify jobs, restarts, the budget and login, and the checks. The orchestrator's entry is a recommendation it already made and that waits on the operator.
4. **A role of the project's own.** A role file that names `awaits-orchestrator` gets the same rule.
5. **Nothing else changes.** The event `thread` is reported as before. Such a thread still awaits the operator in the inbox, on the dashboard, and in [ADR-0205](0205-flai-serve-reminds-the-operator-of-a-thread-that-awaits-them-past-threads.md)'s reminder. `answer_threads` passes over the same threads as before.

## Consequences

- An entry `flai serve` writes on the starved board's thread starts no orchestrator run. The eleven runs I-0445 counts would not have started.
- The orchestrator's `ready-empty` reason still runs when the ready column drains. It is the reason meant for an empty board.
- A thread a story's agent or a planner writes on, awaiting the operator, starts a run as before, so the orchestrator can answer or recommend.
- When the operator answers on a `flai serve` thread, the thread no longer awaits the operator, and nothing changes for the orchestrator.
- A story's agent that writes on a thread `flai serve` opened, leaving it awaiting the operator, makes it a reason again, since the newest entry is then the agent's.

## Alternatives considered

- **Leave the check to the orchestrator's prompt.** The prompt already tells it to pass over such threads, and it does. The cost is the run itself, which only `flai serve` can spare.
- **Make the starved board's thread await no one.** ADR-0285 §6 wants the inbox, the dashboard, and the reminder to show it to the operator, and a thread that awaits no one is shown by none of them.
- **Judge the author who opened the thread, not the newest entry.** An entry by `flai serve` or a pending recommendation on a thread an agent opened would still start a run with nothing to do. `answer_threads` judges the last entry too.
- **Leave out `flai serve`'s author only.** The orchestrator's pending recommendation and any other author's entry would still start runs the orchestrator passes over. Naming the authors it may answer keeps the trigger and `answer_threads` in step.
