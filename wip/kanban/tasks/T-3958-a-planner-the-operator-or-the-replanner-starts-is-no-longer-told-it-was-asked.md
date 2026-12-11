---
id: T-3958
type: task
nature: remediation
title: A planner the operator or the replanner starts is no longer told it was asked again on a thread named by its trigger
status: done
parent: S-0940
owner: alex
created: 2026-12-11T04:55:17Z
updated: 2026-12-11T05:25:13Z
transitions:
  - to: ready
    at: 2026-12-11T05:05:50Z
    by: system-flow
  - to: in-progress
    at: 2026-12-11T05:05:50Z
    by: system-flow
  - to: done
    at: 2026-12-11T05:25:13Z
    by: system-flow
stream: S-0940
tags: [cli]
touches: [flai/internal/serve/plan.go, flai/internal/serve/plan_test.go]
after: [T-3954]
usage:
  source: log
  seconds: 1163
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 552
      output: 2619
      cache_read: 416380
      cache_write: 22042
      cost: 0.3141
---
# T-3958 A planner the operator or the replanner starts is no longer told it was asked again on a thread named by its trigger

## Work

`launcher.plan` in `flai/internal/serve/plan.go` takes `askedOn, _ := orchestratorAsked(trigger)` and drops the second result. When the trigger does not start with the orchestrator's prefix, `orchestrator;` and a space, `orchestratorAsked` returns the trigger itself as `thread`, because `strings.CutPrefix` gives back its input when the prefix is absent. A planner the operator asked for (trigger `asked`), or one the replanner started on its own triggers (`replan.go`, such as `reordered`), therefore gets the planner role's `{{if .AskedOn}}` start prompt. That prompt says the orchestrator asked for the item to be planned again and tells the planner to read a thread named `asked`, which does not exist. planner-S-0940's own start prompt showed this. A planner misled about why it runs revisits instead of planning, so the orchestrator's and the operator's plans come out inconsistent.

Make `orchestratorAsked` return an empty thread whenever the trigger is not the orchestrator's, and have `launcher.plan` use the thread only when the second result is true. Cover it in `plan_test.go`: the start request for `asked`, for a replanner trigger, and for `orchestrator` names no thread; for `orchestrator; TH-nnnn` it names the thread. No test covers `orchestratorAsked` today; the one at `plan_test.go` for TH-0579 covers only the orchestrator's case.

This task waits for T-3954 only because both change `flai/internal/serve/plan.go`, and two tasks of one layer do not touch the same path.

## Done when

- [ ] A planner started with trigger `asked`, with a replanner trigger, or with `orchestrator` gets the start prompt that names no thread
- [ ] A planner started with `orchestrator; TH-nnnn` still gets the prompt that names TH-nnnn
- [ ] `flai test flai/internal/serve/plan.go flai/internal/serve/plan_test.go` passes

## Notes
