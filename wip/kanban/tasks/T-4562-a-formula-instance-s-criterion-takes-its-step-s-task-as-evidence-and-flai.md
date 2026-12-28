---
id: T-4562
type: task
nature: improvement
title: A formula instance's criterion takes its step's task as evidence, and flai formula stop records it
status: done
parent: S-1064
owner: alex
created: 2026-12-28T19:58:43Z
updated: 2026-12-28T22:04:02Z
transitions:
  - to: ready
    at: 2026-12-28T21:15:40Z
    by: system-flow
  - to: in-progress
    at: 2026-12-28T21:15:40Z
    by: system-flow
  - to: done
    at: 2026-12-28T22:04:02Z
    by: agent-S-1064
stream: S-1064
tags: [cli]
touches: [flai/cmd/formula_stop.go, flai/cmd/formula_stop_test.go, flai/internal/workitem/evidence.go, flai/internal/workitem/evidence_test.go, flai/internal/verify/evidence.go, flai/internal/verify/evidence_test.go, flai/internal/mcpserver/criteria.go, flai/internal/mcpserver/criteria_test.go, flai/cmd/criteria.go, flai/cmd/criteria_test.go, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-4530, T-4531]
usage:
  source: log
  seconds: 2902
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 213
      output: 24018
      cache_read: 4254543
      cache_write: 190832
      cost: 2.3988
---
# T-4562 A formula instance's criterion takes its step's task as evidence, and flai formula stop records it

## Work

Criteria 1 and 3, for a story with `formula:`. It waits for T-4530 and T-4531, whose tools and move check it widens.

An instance's criteria are its steps, and its branch may change nothing (S-1068 is one). So no criterion of it can name a changed file, and without this task its agent could tick none.

- For a story with `formula:`, a tick takes the step's task, such as `T-4551`, in place of the commit, files, and test. The orchestrator's acceptance already takes `- <n>: T-nnnn done` for the same reason (ADR-0271). Refuse a task that is not the instance's, or is not done.
- Refuse a task as evidence on a story with no `formula:`.
- `flai formula stop` (`flai/cmd/formula_stop.go`) ticks the stopped step's criterion and those of the steps it skips, by calling `itemedit.Tick` itself. Have it record each one's task. It rewords a skipped criterion, so key its evidence on the new words.
- The move to review holds such evidence when the task is done, or was cancelled by the stop.

## Done when

- Tests cover the success path: an instance's criteria ticked by their tasks go to review with no changed file, and so do those `flai formula stop` ticked. They also cover the failure paths:
  - a task of another story is refused
  - a task not yet done is refused
  - a task as evidence on a story with no `formula:` is refused
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1064.
