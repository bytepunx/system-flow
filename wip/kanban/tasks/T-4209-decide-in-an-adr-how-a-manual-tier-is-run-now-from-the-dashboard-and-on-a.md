---
id: T-4209
type: task
nature: improvement
title: Decide in an ADR how a manual tier is run now from the dashboard and on a schedule flai serve keeps
status: backlog
parent: S-0985
owner: alex
created: 2026-12-17T08:36:50Z
updated: 2026-12-17T08:36:50Z
transitions: []
stream: S-0985
tags: [flai, dashboard]
touches: [design/adrs/README.md]
---
# T-4209 Decide in an ADR how a manual tier is run now from the dashboard and on a schedule flai serve keeps

## Work

Write an ADR, refining ADR-0385, from I-0493's instance and the story's `### Planning` note. Decide each of these, with the alternatives weighed:

- Where a manual tier's schedule lives: a setting `tests.<name>.schedule`, modelled on `roles.<name>.schedule` (`flai/internal/manifest/settings.go`, `ScheduleSetting` in `manifest_roles.go`), or a `schedule` field on the tier, which `flai manifest set tests=` rewrites whole. Its form is a five-field cron expression in UTC or `daily`, as `analysis.schedule` takes (`cron.Parse`), and it is refused on a tier that is not `manual`.
- The gate: a host action of its own for a manual tier's runs, or the `checks` host action. `checks` also gates the merge queue's runs (`flai/internal/serve/mergequeue.go`), so reusing it would turn paid runs on for every project with checks on.
- What a run keeps under `.flai-cache`: its verdict, its findings, and its log. Whether a time missed while `flai serve` was down comes round once, as the formula and analysis schedules do in memory.
- The notice: one thread to the operator on `system-flow.yaml` when a scheduled run fails, resolved when a later run passes.
- The host API: `test.run` given a tier by name, which its `testArgs` cannot take today, and a read of the manual tiers with their schedule, next time, and last run.
- The dashboard: an Ops › Tests page that runs a manual tier now, shows its last run, and sets its schedule.
- Why the provider's key stays in the environment `flai serve` runs in, which `docs/operators/index.md` § What you still do in a shell already keeps there with its reason.

Run `flai adr new`, then `flai adr accept` once written. This task waits for none: every later task builds what it decides.

## Done when

- The ADR is accepted and `design/adrs/README.md` lists it.
- It names the key, the gate, the record, the notice, the host methods, and the page, each with its reason.
- `flai check --strict` passes.

## Notes
