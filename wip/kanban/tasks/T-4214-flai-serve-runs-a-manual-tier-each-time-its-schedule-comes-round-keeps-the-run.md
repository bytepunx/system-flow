---
id: T-4214
type: task
nature: improvement
title: flai serve runs a manual tier each time its schedule comes round, keeps the run, and tells the operator when it fails
status: backlog
parent: S-0985
owner: alex
created: 2026-12-17T08:37:08Z
updated: 2026-12-17T08:37:08Z
transitions: []
stream: S-0985
tags: [flai]
touches: [flai/internal/serve/tier_schedule.go, flai/internal/serve/tier_schedule_test.go, flai/internal/serve/serve.go, flai/internal/hostapi/writes_actions.go, flai/cmd/serve_actions.go, flai/cmd/serve_actions_test.go, docs/users/flai-reference.md]
after: [T-4211]
---
# T-4214 flai serve runs a manual tier each time its schedule comes round, keeps the run, and tells the operator when it fails

## Work

Add a scheduler in `flai/internal/serve/tier_schedule.go`, modelled on `formulaScheduler` in `formula_schedule.go`. Construct it and call its `look` where `serve.go` constructs and calls `newFormulaScheduler`'s: at start, at every watcher look, and each minute.

At each look, while the host action T-4209's ADR names is on for the project, it reads each manual tier's schedule through the reader T-4211 adds. Each time one comes round it runs `flai test <tier> --json` in the project's main checkout, with `flai serve`'s environment. It keeps the run's verdict, findings, and log under `.flai-cache` where the ADR says, and journals it as the formula scheduler does. One run of a tier at a time.

When a scheduled run fails, it opens one thread to the operator on `system-flow.yaml` naming the tier, the first findings, and the log. It adds no second thread while that one is open, and resolves it when a later run passes. Export what the host API needs to read the last run.

When the ADR names a new host action, add it to `Actions` in `flai/internal/hostapi/writes_actions.go` with its text, and to `hostActions` in `flai/cmd/serve_actions.go`. Regenerate `docs/users/flai-reference.md` with `make flai-reference` if the help changes. When the ADR keeps `checks`, change its text to say it runs a manual tier on its schedule.

It waits for T-4211, whose reader gives each manual tier's schedule.

## Done when

- A test with a fake clock shows a manual tier run when its schedule comes round with the host action on, and not with it off.
- A test shows a failed run open one thread on `system-flow.yaml`, a second failure add none, and a pass resolve it.
- The run's record and log are where the ADR says, and a test reads them back.
- `flai test` passes on the paths changed.

## Notes
