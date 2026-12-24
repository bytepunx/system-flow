---
id: T-4424
type: task
nature: improvement
title: The hold's thread and the budget texts carry Clear the hold in place of flai serve budget clear
status: done
parent: S-1039
owner: alex
created: 2026-12-23T03:58:55Z
updated: 2026-12-24T22:10:40Z
transitions:
  - to: ready
    at: 2026-12-24T21:58:45Z
    by: agent-S-1039
  - to: in-progress
    at: 2026-12-24T21:58:45Z
    by: agent-S-1039
  - to: done
    at: 2026-12-24T22:10:40Z
    by: agent-S-1039
stream: S-1039
tags: [cli]
touches: [flai/internal/serve/budget_thread.go, flai/internal/serve/budget_thread_test.go, flai/internal/serve/budget.go, flai/internal/serve/budget_test.go, flai/internal/serve/start_test.go, flai/internal/serve/plan_test.go]
after: [T-4423]
usage:
  source: log
  seconds: 715
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 21
      output: 5024
      cache_read: 1699567
      cache_write: 44975
      cost: 0.7059
  strategic:
    - kind: orchestrator
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 18
          cache_read: 74493
          cache_write: 15365
          cost: 0.0337
---
# T-4424 The hold's thread and the budget texts carry Clear the hold in place of flai serve budget clear

## Work

Criterion 2. It waits for T-4423, whose method the action names.

- `flai/internal/serve/budget_thread.go` (about line 301): the thread carries the method as **Clear the hold** for its provider.
- `flai/internal/serve/budget.go` (about lines 326, 734, and `BudgetClearCommand` at 835–889): where the text is for the operator, carry the action and drop the command; keep it where a shell user or an agent reads it.

## Done when

- Tests in `budget_thread_test.go` and `budget_test.go` find the action.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
