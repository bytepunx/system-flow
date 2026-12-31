---
id: T-4706
type: task
nature: improvement
title: Each table of host API writes registers itself in its own file, so that a new table changes no shared line
status: done
parent: S-1092
owner: alex
created: 2026-12-30T12:43:38Z
updated: 2026-12-30T16:15:49Z
transitions:
  - to: ready
    at: 2026-12-30T15:51:56Z
    by: agent-S-1092
  - to: in-progress
    at: 2026-12-30T15:51:56Z
    by: agent-S-1092
  - to: done
    at: 2026-12-30T16:15:49Z
    by: agent-S-1092
stream: S-1092
tags: [cli]
touches: [flai/internal/hostapi/action_spec.go, flai/internal/hostapi/action_spec_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_spec.go, flai/internal/hostapi/components.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/images.go, flai/internal/hostapi/logs.go, flai/internal/hostapi/formulas.go, flai/internal/hostapi/budget.go, flai/internal/hostapi/assistant.go, flai/internal/hostapi/upgrade.go, flai/internal/hostapi/checks_state.go, flai/internal/hostapi/usage.go, flai/internal/hostapi/forge_push.go, flai/internal/hostapi/design.go]
after: [T-4705]
usage:
  source: log
  seconds: 1433
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 70
      output: 801
      cache_read: 97461
      cache_write: 7619
      cost: 0.0917
---
# T-4706 Each table of host API writes registers itself in its own file, so that a new table changes no shared line

## Work

Waits for T-4705, whose first decision this builds.

`writeTables` in `flai/internal/hostapi/action_spec.go` calls 14 spec functions on four lines, and each host API story that made a table added its call to the last of them. Replace the list with a registration: each file that defines a table registers it with one top-level declaration beside the function, and `writeTables(now, git)` builds the tables from what is registered. Keep its signature, so that `writeMethods`, `writeSpec`, and the tests that call it stay as they are.

- The tables are `specs`, `componentSpecs`, `klusterSpecs`, `imageSpecs`, `logSpecs`, `formulaSpecs`, `budgetSpecs`, `assistantSpecs`, `queueSpecs`, `upgradeSpecs`, `checksStateSpecs`, `usageSpecs`, `forgePushSpecs`, and `designSpecs`. Three take arguments: `assistantSpecs(now)`, `queueSpecs(now, git)`, and `upgradeSpecs(git)`.
- The order in which files register is not a contract. Today a method that two tables hold would be taken silently from the last. Make that a failure a test finds, naming the method.
- `klusterForwardSpecs`, `importSpecs`, `settingsSpecs`, `itemSpecs`, `hostSpecs`, `itemWriteSpecs`, and `streamSpecs` are parts of other tables or are served apart. Leave them.
- Rewrite the comments of `writeTables` and `writeMethods` that speak of its order.

## Done when

- No file lists the spec functions of the others, and adding a table changes only the file that defines it.
- `flai hostapi` with no arguments lists the same methods as before the change.
- Tests in `action_spec_test.go` cover the success case, a registered table's methods found by `writeSpec` with `now` and `git` passed through, and the failures: a method in two tables is reported by name, and a method no table holds is no write.
- `TestTheActionLookupSeesEveryWrite`, `TestTheDashboardAsksForExactlyWhatFlaiOffers`, and `TestEveryActionFlaiMakesNamesAWriteTheDashboardMayCall` pass unchanged.
- `flai test` passes on the changed paths.

## Notes
