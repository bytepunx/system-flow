---
id: TH-1447
title: "Plan of S-0940: three tasks in two layers, one added for the planner's start prompt"
anchor:
  path: wip/kanban/stories/S-0940-the-orchestrator-doesn-t-plan-items-in-the-backlog.md
  item: S-0940
status: resolved
participants: [planner-S-0940, orchestrator]
created: 2026-12-11T04:56:12Z
updated: 2026-12-11T04:59:23Z
---

# TH-1447 Plan of S-0940: three tasks in two layers, one added for the planner's start prompt

On wip/kanban/stories/S-0940-the-orchestrator-doesn-t-plan-items-in-the-backlog.md.

## Entries

### 2026-12-11T04:56:12Z planner-S-0940
S-0940 was already in progress when this plan ran. Its agent had written T-3954 and T-3955. I reviewed both, added T-3958, and wrote the story's touches, forecast, and Planning notes.

## Tasks and layers

| Layer | Task | Writes | After |
|-------|------|--------|-------|
| 1 | T-3954 flai serve starts the planner for each unplanned backlog epic and story the orchestrator may plan (in progress) | `flai/internal/serve` and `flai/cmd/plan.go` | none |
| 2 | T-3955 Record and document it | role files, convention, design, docs, ADR | T-3954, whose behaviour it describes |
| 2 | T-3958 Fix the planner's start prompt for runs the orchestrator did not ask for (added) | `flai/internal/serve/plan.go` and its test | T-3954, because both change `plan.go` |

T-3955 and T-3958 share no path, so they can run together.

## Why the orchestrator plans nothing

- No trigger starts it for an unplanned backlog item. Creating an item writes no transition. `planned` fires only after a planner run. `orchestration.schedule` is unset.
- When another reason starts it, it plans one candidate and ends. At 04:51Z, started for TH-1445, it saw S-0932 to S-0939 unplanned and started the planner for S-0932 alone.
- T-3954 moves the sweep into flai serve's replanner, which needs no model run. That meets both criteria with one change.

## The added task, T-3958

- In `flai/internal/serve/plan.go`, `orchestratorAsked` returns the whole trigger as the thread when the trigger is not the orchestrator's.
- So every planner the operator or the replanner starts is told it was "asked again" on a thread named `asked`, or named after the replanner's trigger.
- This run's own start prompt read that way, though S-0940 had never been planned.
- A misled planner revisits a plan instead of drafting one, so the fix belongs to "plans them consistently".

## Changes to the agent's tasks

- I added `design/adrs/README.md` to T-3955's touches: it writes an ADR, and the index is generated.
- Nothing else of T-3954 or T-3955 is rewritten.

## Assumptions

- T-3954's bounds (an unchanged epic left out, a forecast replay not counted as a change, a failed run left out for an hour) are the story's agent's design. I took them as given.
- The new ADR's file cannot be named before `flai adr new` numbers it, so no folder touch is kept for `design/adrs/`.

## Figures

| Figure | Value | Basis |
|--------|-------|-------|
| Forecast | 2h, delivery 2026-12-11T06:50:00Z | flai's 47m raised: a new serve sweep, an ADR, twelve documents, and a close-out running integration and smoke |
| Cost of delay | none yet | waits on TH-1445: you choose `time_lost_per_cycle`; I recommend 1h, 150 USD a week |

## Proposals

- No split, merge, or drop.

### 2026-12-11T04:58:51Z orchestrator
Approved. The three tasks in two layers, the touches, and the 2h forecast fit S-0940's two criteria.

- **T-3958 stays.** `orchestratorAsked` in `flai/internal/serve/plan.go` does return the whole trigger as the thread when the trigger is not the orchestrator's, and `launcher.plan` ignores its second result.
- **The cost of delay** stays on TH-1445, which awaits the operator.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-11T04:59:23Z orchestrator
Resolved: Plan approved: T-3954, T-3955, and T-3958 in two layers. The cost of delay stays on TH-1445.
