---
id: S-0985
type: story
nature: improvement
title: The gateway checks are run and scheduled only in a shell, with flai test gateway and the host's own scheduler
status: done
owner: alex
created: 2026-12-17T08:26:27Z
updated: 2026-12-17T15:16:50Z
transitions:
  - to: ready
    at: 2026-12-17T08:38:04Z
    by: assistant-c-20261217T082810Z-f9ac7c
  - to: in-progress
    at: 2026-12-17T12:40:17Z
    by: agent-S-0985
  - to: review
    at: 2026-12-17T15:15:10Z
    by: agent-S-0985
  - to: done
    at: 2026-12-17T15:16:50Z
    by: orchestrator
tags: [flai, flaiover, dashboard]
topics: [testing, dashboard]
touches: [design/adrs/README.md, flai/internal/manifest/manifest_tests.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/tier_schedule_test.go, flai/internal/serve/serve.go, flai/internal/hostapi/writes_actions.go, flai/cmd/serve_actions_test.go, docs/users/flai-reference.md, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_describe.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts, flaiover/src/routes/api/tests/+server.ts, flaiover/src/routes/api/tests/tests.test.ts, flaiover/src/routes/api/tests/run/+server.ts, flaiover/src/routes/ops/tests/+page.svelte, flaiover/src/routes/ops/tests/tests.svelte.test.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, flaiover/src/lib/settings.ts, docs/operators/settings.md, docs/operators/index.md, docs/contributors/index.md, docs/users/flaiover.md, design/system/project-manifest.md, design/system/flaiover-dashboard.md, design/system/flai-cli.md, design/conventions/tooling.md, design/issues/I-0493-the-gateway-checks-are-run-and-scheduled-only-in-a-shell-with-flai-test-gateway.md, design/issues/summary.md, design/adrs/0391-a-manual-tier-is-run-from-the-dashboard-s-tests-page-and-on-a-schedule-the.md, flai/internal/manifest/manifest.go, flai/cmd/test.go, flai/cmd/test_test.go, flai/internal/tierrun/record.go, flai/internal/tierrun/record_test.go, flai/internal/guard/guard_tables.go, design/conventions/code-quality.md, design/system/agent-adapters.md, docs/users/flai.md, flaiover/src/lib/server/tests.ts]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 9302
  priced_by: harness
  turns:
    - day: 2026-12-17
      ceremony: 4
      work: 102
  subagents:
    - type: explorer
      runs: 1
      calls: 42
      cost: 0.2709
      last: 2026-12-17T12:41:02Z
    - type: general-purpose
      runs: 6
      calls: 305
      cost: 17.0609
      last: 2026-12-17T14:26:42Z
  models:
    - model: claude-haiku-5-5
      input: 86
      output: 29665
      cache_read: 4323888
      cache_write: 146973
      cost: 0.2709
    - model: claude-opus-5-5
      input: 3068
      output: 270939
      cache_read: 48535845
      cache_write: 1966226
      cost: 26.2888
  strategic:
    - kind: planner
      seconds: 47
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 14
          output: 2329
          cache_read: 1351037
          cache_write: 14233
          cost: 0.4307
    - kind: orchestrator
      seconds: 138
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 32
          output: 344
          cache_read: 1465114
          cache_write: 130213
          cost: 0.5761
        - model: claude-sonnet-5-5
          input: 4
          output: 48
          cache_read: 14246
          cache_write: 32062
          cost: 0.039
cost_of_delay:
  inputs:
    penalty_per_week: 50
    by: orchestrator
    at: 2026-12-17T08:30:18Z
  value: 50
  by: planner-S-0985
  at: 2026-12-17T08:30:59Z
forecast:
  duration: 1h41m
  delivery: 2026-12-17T15:01:00Z
  basis: "Its own forecast of 1h41m; 1st in the pull order with an in-progress limit of 2, behind S-0986 and S-0993."
  by: flai
  at: 2026-12-17T12:10:58Z
finalized:
  by: system-flow
  at: 2026-12-17T08:37:53Z
---
# S-0985 The gateway checks are run and scheduled only in a shell, with flai test gateway and the host's own scheduler

## Goal

This story remediates [I-0493](../../../design/issues/I-0493-the-gateway-checks-are-run-and-scheduled-only-in-a-shell-with-flai-test-gateway.md), "The gateway checks are run and scheduled only in a shell, with flai test gateway and the host's own scheduler". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0493 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0493 is closed with `flai issue close I-0493 --reason` saying what fixed it

## Tasks
- T-4209 Decide in an ADR how a manual tier is run now from the dashboard and on a schedule flai serve keeps
- T-4211 A manual tier takes a schedule the manifest holds, which flai manifest set writes and flai check validates
- T-4214 flai serve runs a manual tier each time its schedule comes round, keeps the run, and tells the operator when it fails
- T-4216 The host API runs a manual tier by name and lists the manual tiers with their schedule and last run
- T-4218 The dashboard's Ops › Tests page runs a manual tier now, shows its last run, and sets its schedule
- T-4219 The design and the guides describe a manual tier's schedule and the Tests page, and drop the hand-written cron and systemd timer
- T-4220 Close I-0493 with flai issue close, saying a manual tier now runs and is scheduled from the Tests page
- T-4221 flai test keeps a manual tier's run under .flai-cache/tests and refuses a second run of it while one holds its lock

## Notes

### Planning

The proposed fix. T-4209 records it in an ADR before any code:

- A `manual` tier may have a schedule, a five-field cron expression in UTC or `daily`, as `analysis.schedule` and a formula's `schedule` take. The recommended key is a setting `tests.<name>.schedule`, modelled on `roles.<name>.schedule`, so `flai manifest set` and the dashboard's `settings.manifest` write reach it without rewriting the `tests` list.
- `flai serve` runs `flai test <tier>` in the main checkout each time a manual tier's schedule comes round, as it makes a formula's instance on its schedule. It keeps each run's verdict and log under `.flai-cache`, opens one thread to the operator on `system-flow.yaml` when a run fails, and resolves it when a later run passes.
- The recommended gate is a host action of its own, not `checks`. `checks` also gates the merge queue's runs, so reusing it would turn paid runs on for every project with checks on.
- The host API's `test.run` takes a tier by name, and a new read lists the manual tiers with their schedule, next time, and last run. A new dashboard page, Ops › Tests, runs a manual tier now, shows its last run, and sets its schedule.
- The gateway's keys stay in the environment `flai serve` runs in. That step already stays in a shell, with its reason, in `docs/operators/index.md` § What you still do in a shell.

Touches, by source:

| Touch | Source |
|-------|--------|
| `design/adrs/README.md` | design: the ADR's generated index; the ADR's own file has no number yet |
| `flai/internal/manifest/manifest_tests.go`, `manifest_test.go`, `settings.go`, `settings_test.go` | layout: `TestTier` with `Manual`, `TestErrors`, and the settings table that holds `roles.<name>.schedule` |
| `flai/internal/serve/tier_schedule.go`, `tier_schedule_test.go`, `serve.go` | layout: new beside `formula_schedule.go`, wired where `serve.go` starts `newFormulaScheduler` |
| `flai/internal/hostapi/writes_actions.go`, `flai/cmd/serve_actions.go`, `serve_actions_test.go`, `docs/users/flai-reference.md` | layout: the host action list, `hostActions`, and the generated reference of `flai serve enable` |
| `flai/internal/hostapi/writes_host.go`, `writes_describe.go`, `writes_test.go`, `tests.go`, `tests_test.go`, `guardreads_test.go` | layout and co-change: `test.run` and its `testArgs`, a new read; D-0612 names `guardreads_test.go` for a new method |
| `flaiover/src/lib/server/agent.ts` | design: D-0612, `REQUIRED_METHODS` and `METHOD_RELEASES` |
| `flaiover/src/routes/api/tests/+server.ts`, `tests.test.ts`, `run/+server.ts`, `flaiover/src/routes/ops/tests/+page.svelte`, `tests.svelte.test.ts`, `flaiover/src/lib/sitemenu.ts`, `sitemenu.test.ts`, `flaiover/src/lib/settings.ts` | layout: as `routes/api/images` and `routes/ops/images` are laid out; `settings.ts` holds the schedule editor's blocks |
| `docs/operators/settings.md` | design: `TestSettingsIndex` needs the key's row |
| `docs/operators/index.md`, `docs/contributors/index.md`, `docs/users/flaiover.md`, `design/system/project-manifest.md`, `design/system/flaiover-dashboard.md`, `design/system/flai-cli.md`, `design/conventions/tooling.md`, `template/CHANGELOG.md` | design: each describes the gateway tier's schedule or the dashboard's Ops pages |
| `design/issues/I-0493-…md`, `design/issues/summary.md` | declared by the criteria: the issue's close |

No folder touch is kept. The story has no `after`: it reads no other open story's output. S-0984 shares `agent.ts`, `sitemenu.ts`, and several docs with it; the trial merge judges that, so no `after` is named.

Figures:

- Forecast 1h41m. `flai forecast` gave 1h17m: 115 s a unit of size over 232 large improvement stories, times size 40. It is raised by 24m for the ADR, which is written before any code and which the touch count does not size. Delivery moves 24m later with it, to 2026-12-17T19:21:00Z.
- Cost of delay 50 USD a week, as `flai cod` works it out from `penalty_per_week` 50. The orchestrator set that input on TH-1504 from the planner's recommendation.

### Accepted by the orchestrator

- Verified: 1055b92a71b16b943d03ebdcd1c67fb95387dcbf
- At: 2026-12-17T15:16:50Z

Verdict: meets all criteria (commit 1055b92a71b16b943d03ebdcd1c67fb95387dcbf)
- 1: design/adrs/0391-a-manual-tier-is-run-from-the-dashboard-s-tests-page-and-on-a-schedule-the.md, flai/internal/manifest/manifest_tests.go, flai/internal/manifest/settings.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/tier_schedule_test.go, flai/internal/serve/serve.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/writes_host.go, flai/internal/tierrun/record.go, flai/internal/tierrun/record_test.go, flai/cmd/test.go, flai/cmd/test_test.go, flaiover/src/routes/ops/tests/+page.svelte, flaiover/src/routes/api/tests/+server.ts, flaiover/src/routes/api/tests/run/+server.ts, flaiover/src/routes/api/tests/tests.test.ts
- 2: design/issues/I-0493-the-gateway-checks-are-run-and-scheduled-only-in-a-shell-with-flai-test-gateway.md, design/issues/summary.md
