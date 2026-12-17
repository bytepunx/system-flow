---
id: T-4214
type: task
nature: improvement
title: flai serve runs a manual tier each time its schedule comes round, keeps the run, and tells the operator when it fails
status: done
parent: S-0985
owner: alex
created: 2026-12-17T08:37:08Z
updated: 2026-12-17T13:54:40Z
transitions:
  - to: ready
    at: 2026-12-17T13:21:25Z
    by: agent-S-0985
  - to: in-progress
    at: 2026-12-17T13:21:25Z
    by: agent-S-0985
  - to: done
    at: 2026-12-17T13:54:39Z
    by: agent-S-0985
stream: S-0985
tags: [flai]
touches: [flai/internal/serve/tier_schedule.go, flai/internal/serve/tier_schedule_test.go, flai/internal/serve/serve.go, flai/internal/hostapi/writes_actions.go, flai/cmd/serve_actions_test.go, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-4211, T-4221]
usage:
  source: log
  seconds: 1994
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 360
      output: 31787
      cache_read: 5694236
      cache_write: 230678
      cost: 3.0842
---
# T-4214 flai serve runs a manual tier each time its schedule comes round, keeps the run, and tells the operator when it fails

## Work

Build ADR-0391 §§ 3, 4, and 5's host action. Add the host action `manual-tests` (`ActionManualTests`) to `Actions` in `flai/internal/hostapi/writes_actions.go`, with text saying what it lets flai serve and the dashboard do, and to `hostActions` in `flai/cmd/serve_actions.go`; off by default, seen by the dashboard. Regenerate `docs/users/flai-reference.md` with `make flai-reference` if the help changes.

Add a scheduler in `flai/internal/serve/tier_schedule.go`, modelled on `formulaScheduler` in `formula_schedule.go`. Construct it and call its `look` where `serve.go` constructs and calls `newFormulaScheduler`'s: at start, at every watcher look, and each minute. At each look, while `manual-tests` is on for the project, it reads `test_schedules` through the reader T-4211 adds. A tier is due when the schedule's `Next` after its last run's start (`tierrun.Last`, T-4221) is at or before now, or, with no record, its `Next` after the time this `flai serve` first read the entry. Then it runs `flai test <tier> --json` in the project's main checkout, in its own environment, one run of a tier at a time (`tierrun.Running` says one is under way), without holding the look, and journals it as the formula scheduler does. `flai test` writes the record (T-4221).

When a scheduled run fails, it opens one thread to the operator on `system-flow.yaml` naming the tier, the first findings, and the log path, modelled on `checks_thread.go`. It adds no second thread while that one is open, and resolves it when the tier's last record passes, whoever ran it.

It waits for T-4211, whose reader gives each manual tier's schedule, and T-4221, whose record says when the tier last ran.

## Done when

- A test with a fake clock and a fake runner shows a manual tier run when its schedule comes round with `manual-tests` on, and not with it off, and a time missed before the start made up once.
- A test shows a failed run open one thread on `system-flow.yaml`, a second failure add none, and a passing record resolve it.
- The test that lists host actions and `TestReferenceIsCurrent` pass.
- `flai test` passes on the paths changed.

## Notes
