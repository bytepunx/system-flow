---
id: T-4424
type: task
nature: improvement
title: The hold's thread and the budget texts carry Clear the hold in place of flai serve budget clear
status: backlog
parent: S-1039
owner: alex
created: 2026-12-23T03:58:55Z
updated: 2026-12-23T06:16:32Z
transitions: []
stream: S-1039
tags: [cli]
touches: [flai/internal/serve/budget_thread.go, flai/internal/serve/budget_thread_test.go, flai/internal/serve/budget.go, flai/internal/serve/budget_test.go, flai/internal/serve/start_test.go, flai/internal/serve/plan_test.go]
after: [T-4423]
usage:
  source: sum
  seconds: 0
  models: []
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
