---
id: T-4710
type: task
nature: improvement
title: The write tests' rows for a table live in that table's own test file, and the actions' expected host actions are a declaration each
status: done
parent: S-1092
owner: alex
created: 2026-12-30T12:44:29Z
updated: 2026-12-30T16:21:46Z
transitions:
  - to: ready
    at: 2026-12-30T16:17:35Z
    by: agent-S-1092
  - to: in-progress
    at: 2026-12-30T16:17:35Z
    by: agent-S-1092
  - to: done
    at: 2026-12-30T16:21:46Z
    by: agent-S-1092
stream: S-1092
tags: [cli]
touches: [flai/internal/hostapi/writes_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/formulas_test.go, flai/internal/hostapi/upgrade_test.go, flai/internal/hostapi/checks_state_test.go, flai/internal/hostapi/usage_test.go, flai/internal/hostapi/design_test.go]
after: [T-4706, T-4709]
usage:
  source: log
  seconds: 251
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 513
      output: 5830
      cache_read: 709133
      cache_write: 55437
      cost: 0.6671
---
# T-4710 The write tests' rows for a table live in that table's own test file, and the actions' expected host actions are a declaration each

## Work

Waits for T-4706, whose registration the tests' tables follow, and for T-4709, which changes `contract_test.go` too.

A story that adds a table of writes also changes `good`, `refused`, and `coveredSpecs` in `flai/internal/hostapi/writes_test.go`, each at its end. TH-1645 names that file. It may change `needs` and `inPullRequest` in `contract_test.go` as well. gofmt aligns the values of a map, so one longer key rewrites the lines around it.

- Let a test file declare the table it covers, its valid calls, and its refused params in one top-level declaration, and build what `good`, `refused`, and `coveredSpecs` hold from those. Move the rows of `formulaSpecs`, `upgradeSpecs`, `checksStateSpecs`, `usageSpecs`, and `designSpecs` to the test files of those tables.
- Keep the rows of `specs()` in `writes_test.go`. Its methods are changed in place and are the bulk of the file.
- In `contract_test.go`, make each action's expected host action a top-level declaration of its own, with whether it needs a project under pull-request acceptance.
- `detachedWrites` copies `usageSpecs()` in by hand. Take it from the registered tables if that leaves the same methods, and leave it otherwise, with the reason in a comment.
- Weaken no check. `TestEveryWriteIsCovered` compares both ways today, and still must.

## Done when

- Adding a table of writes with its tests changes no line of `writes_test.go` or `contract_test.go`, except that an action's expected host action is a declaration added to the latter.
- The same methods are covered as before the change, counted before and after.
- `TestEveryWriteIsCovered` fails, naming the method, for one with no valid call, one with no refusal, one declared twice, and a call declared for a method no covered table holds. Each failure is tested on declarations the test makes.
- `flai test` passes on the changed paths.

## Notes
