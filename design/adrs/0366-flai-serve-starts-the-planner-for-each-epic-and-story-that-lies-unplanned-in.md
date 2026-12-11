---
id: ADR-0366
title: "flai serve starts the planner for each epic and story that lies unplanned in the backlog, under the orchestrator's planning permissions"
status: accepted
date: 2026-12-11
supersedes: []
superseded_by: []
refines: [ADR-0084, ADR-0119, ADR-0209, ADR-0222]
---

# ADR-0366 flai serve starts the planner for each epic and story that lies unplanned in the backlog, under the orchestrator's planning permissions

## Context

With `plan_backlog_epics` and `plan_backlog_stories` on, the orchestrator is to ask for the planner on each backlog epic and story `flai plan --candidates` lists ([ADR-0119](0119-with-plan-backlog-stories-on-the-orchestrator-asks-the-planner-for-each-backlog.md)). Since [ADR-0209](0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md) it runs only for a reason an event gives, and ends. No event says that an unplanned item lies in the backlog. Creating an item is not a move, `draft-changed` is about a story that is still a draft, and `orchestration.schedule` is unset by default. So the orchestrator listed the candidates only when something else started it. On 2026-12-11 eight stories the operator had finalized lay unplanned with both permissions on and no planner run on any of them, until a thread on another story woke it (S-0940).

Nothing about the items that lack a plan needs judging. `flai plan --candidates` lists them by rule, and the orchestrator was told to start the planner for each one listed and for no other. An item planned before, on which the operator has written since, is different: whether the words ask for another plan is a judgement ([ADR-0222](0222-with-plan-backlog-epics-or-plan-backlog-stories-on-the-orchestrator-may-ask-the.md)).

## Decision

`flai serve` starts the planner itself, with no model, for each epic and story that lies unplanned in the backlog, under the orchestrator's permissions.

1. **When.** At each of its looks, at most a minute apart, the replanner lists the planning candidates (`serve.PlanCandidates`, what `flai plan --candidates` prints) and queues the planner for each one that lacks a plan: an epic while `plan_backlog_epics` is on, a story while `plan_backlog_stories` is. Both host actions, `plan` and `orchestrate`, must be on, and the operator must not hold the orchestrator stopped. The queue, its one planner at a time, its refusals, and its wait on the budget state are the replanner's own ([ADR-0084](0084-flai-serve-plans-again-on-its-own-behind-the-plan-host-action-on-an-edit-when.md)). Epics come first, then stories, by ID. The run's trigger is `backlog`.
2. **The files, not events.** What the backlog queued is taken off and judged again at each look. An item planned, moved, or no longer permitted before its turn is not planned.
3. **What waits.** An item edited within `orchestration.coalesce` (30 s by default), which may still be being written. A story whose epic's planner asked the operator something not yet answered.
4. **No repeats.** An epic, like a story before, is no candidate once its planner has run, until it or a story under it changes. The replay of a forecast, which `flai` writes, is not a change. A run that failed keeps its item back for an hour and no longer, so that a start that could not be made, or the usage limit, does not leave it unplanned for good.
5. **What stays the orchestrator's.** A candidate that names a `thread`, planned before and written on since, is its to judge. So are the story planner's threads under `plan_backlog_stories`. It may still start the planner for any candidate, and flai still refuses a second planner on one item. Its role file tells it to leave the rest to `flai serve`.

## Consequences

- An unplanned epic or story is planned within a minute or so of entering the backlog, or after the planners ahead of it, whatever else happens in the project, and at no cost in orchestrator runs.
- With the permissions on, everything unplanned in the backlog is planned, one planner run each, which is spend. That is what the permissions already said; now it happens. An operator who does not want it turns the permission off, or holds the orchestrator.
- An item whose planner worked and left its plan incomplete without asking waits for a change. Only a failed run is retried on the clock.
- The `orchestrator` trigger now marks a plan asked for by the orchestrator alone, so `serve/agents.json` and the planner's activity tell the two apart.

## Alternatives considered

- **An event, `unplanned`, that starts the orchestrator.** It costs an orchestrator run, about 120 s and half a million cached tokens, to make a call that a rule decides. Events missed while flai serve is down leave the item unplanned, as now.
- **Set `orchestration.schedule` by default.** It wakes the orchestrator on the clock whether or not anything lies unplanned, and either lags or costs.
- **Have each orchestrator run list the candidates whatever its reasons.** It already may. Nothing starts a run when nothing else happens, which was the defect.
- **Under the `plan` host action alone.** The operator's permission to spend on the whole backlog is the orchestrator's, off by default; `plan` alone lets flai serve refresh plans and the operator ask.
