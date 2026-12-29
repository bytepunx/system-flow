---
id: T-4523
type: task
nature: improvement
title: flai serve starts the planner on its item when a thread a planner opened is replied to
status: done
parent: S-1063
owner: alex
created: 2026-12-24T17:19:58Z
updated: 2026-12-29T10:52:49Z
transitions:
  - to: ready
    at: 2026-12-29T09:57:09Z
    by: agent-S-1063
  - to: in-progress
    at: 2026-12-29T09:57:09Z
    by: agent-S-1063
  - to: done
    at: 2026-12-29T10:52:49Z
    by: agent-S-1063
stream: S-1063
tags: [cli]
touches: [flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/replan.go]
after: [T-4521, T-4557]
usage:
  source: log
  seconds: 3340
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 212
      output: 33653
      cache_read: 5114984
      cache_write: 360400
      cost: 3.6227
---
# T-4523 flai serve starts the planner on its item when a thread a planner opened is replied to

## Work

Criteria 1, 3, and 4, for the planner. It waits for T-4521, which names a planner and its item as a thread's owner.

- In `flai/internal/serve/plan.go`, start the planner on its item when a thread a planner opened has a reply and no planner run for that item is under way. Start it as the orchestrator's planner run for a thread is started (`PlanForOrchestrator`, S-0524), with the thread named and the trigger logged.
- Start it once per reply, behind the `plan` host action. With the action off, start nothing and log why.

## Done when

- Tests cover the success path: the operator's answer on a planner's cost of delay thread starts the planner on that epic. They also cover the failure paths:
  - a planner run under way is not started again
  - the planner's own entry starts nothing
  - the `plan` action off starts nothing and logs it
  - two replies start one run
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
