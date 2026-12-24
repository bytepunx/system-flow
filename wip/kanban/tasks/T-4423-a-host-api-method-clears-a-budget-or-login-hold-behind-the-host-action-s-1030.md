---
id: T-4423
type: task
nature: improvement
title: A host API method clears a budget or login hold, behind the host action S-1030 names
status: backlog
parent: S-1039
owner: alex
created: 2026-12-23T03:58:51Z
updated: 2026-12-23T03:58:51Z
transitions: []
stream: S-1039
tags: [cli]
touches: [flai/internal/hostapi/budget.go, flai/internal/hostapi/budget_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/contract_test.go]
---
# T-4423 A host API method clears a budget or login hold, behind the host action S-1030 names

## Work

Criterion 1. It waits for nothing in this story; the story waits for S-1031 and S-1032.

- Add the method's spec in a new `budget.go` and merge it in `writeMethods` (`flai/internal/hostapi/writes_methods.go`). Its `build` runs `flai serve budget clear` with the provider, or all, as `flai/cmd/serve_budget.go` takes them. Give it the host action S-1030 decides and a `describe` for the journal.
- Add it to the contract test (`contract_test.go`).

## Done when

- Tests in `budget_test.go` cover a run, a refusal with the host action off, and a provider that has no hold.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
