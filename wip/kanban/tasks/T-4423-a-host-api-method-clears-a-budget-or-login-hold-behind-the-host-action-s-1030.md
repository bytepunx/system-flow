---
id: T-4423
type: task
nature: improvement
title: A host API method clears a budget or login hold, behind the host action S-1030 names
status: done
parent: S-1039
owner: alex
created: 2026-12-23T03:58:51Z
updated: 2026-12-24T21:44:47Z
transitions:
  - to: ready
    at: 2026-12-24T21:14:14Z
    by: agent-S-1039
  - to: in-progress
    at: 2026-12-24T21:14:14Z
    by: agent-S-1039
  - to: done
    at: 2026-12-24T21:44:47Z
    by: agent-S-1039
stream: S-1039
tags: [cli]
touches: [flai/internal/hostapi/budget.go, flai/internal/hostapi/budget_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/action_spec.go, flai/internal/hostapi/guardreads_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/cmd/serve_budget.go, flai/cmd/serve_budget_test.go, flaiover/src/lib/server/agent.ts]
usage:
  source: log
  seconds: 1832
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 106
      output: 662
      cache_read: 6376284
      cache_write: 280936
      cost: 2.7382
---
# T-4423 A host API method clears a budget or login hold, behind the host action S-1030 names

## Work

Criterion 1. It waits for nothing in this story; the story waits for S-1031 and S-1032.

- Add the method's spec, `budget.clear`, in a new `budget.go` and merge it in `writeMethods` (`flai/internal/hostapi/writes_methods.go`, through `writeTables`). Its `build` runs `flai serve budget clear` with the provider key, or with none for every hold, as `flai/cmd/serve_budget.go` takes them. Its host action is `settings`, held host-wide (`hostwide: true`), as TH-1585 recommends: a clear lifts the hold on every project the host serves, and the guard treats the budget state as host configuration. Give it a `describe` for the journal.
- Add the constructor `ClearHold(provider)` to `flai/internal/actions`, labelled **Clear the hold**, followed with kind `answer`, and add it to `Examples()`, so that T-4424's thread and the contract test use it.
- Add it to the contract test (`contract_test.go`).

## Done when

- Tests in `budget_test.go` cover a run, a refusal with the host action off, and a provider that has no hold.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. agent-S-1039 added the `actions` constructor and its two touches, and wrote the host action TH-1585 recommends.
