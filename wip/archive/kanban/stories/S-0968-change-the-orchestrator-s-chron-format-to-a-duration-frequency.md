---
id: S-0968
type: story
nature: improvement
title: Change the orchestrator's chron format to a duration frequency
status: done
owner: alex
created: 2026-12-15T19:09:42Z
updated: 2026-12-15T20:17:02Z
transitions:
  - to: ready
    at: 2026-12-15T19:25:32Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-15T19:26:46Z
    by: agent-S-0968
  - to: review
    at: 2026-12-15T20:15:07Z
    by: agent-S-0968
  - to: done
    at: 2026-12-15T20:17:02Z
    by: orchestrator
tags: [dashboard, cli]
topics: [orchestration]
touches: [flaiover/src, flai/cmd, design/adrs, design/adrs/README.md, flai/internal/cron/cron.go, flai/internal/cron/cron_test.go, flai/internal/manifest/manifest_strategic.go, flai/internal/manifest/manifest_accept.go, flai/internal/manifest/settings.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings_test.go, flai/cmd/manifest.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/serve/orchestrate_test.go, flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts, flaiover/src/lib/components/StrategicSettings.svelte, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, flaiover/src/routes/workflow/orchestrator/orchestrator.svelte.test.ts, design/components/flaiover/src/lib/components/StrategicSettings.examples.json, docs/operators/settings.md, docs/operators/index.md, docs/users/flai.md, docs/users/flai-reference.md, docs/users/flaiover.md, design/system/project-manifest.md, design/system/strategic-agents.md, design/system/flaiover-dashboard.md, flai/internal/cron/span.go, flai/internal/cron/span_test.go, flai/internal/serve/orchestrate_quiet_test.go, design/system/flai-cli.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2910
  priced_by: harness
  turns:
    - day: 2026-12-15
      test_runs: 1
      work: 33
  models:
    - model: claude-opus-5-5
      input: 3435
      output: 72089
      cache_read: 6027526
      cache_write: 589868
      cost: 7.3699
  strategic:
    - kind: planner
      seconds: 411
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 88
          output: 38730
          cache_read: 4714486
          cache_write: 169066
          cost: 0.3329
        - model: claude-opus-5-5
          input: 60
          output: 25195
          cache_read: 5643027
          cache_write: 245159
          cost: 3.594
    - kind: orchestrator
      seconds: 198
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 38
          output: 254
          cache_read: 1611051
          cache_write: 318806
          cost: 0.6848
        - model: claude-sonnet-5-5
          input: 6
          output: 47
          cache_read: 44961
          cache_write: 44202
          cost: 0.0755
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h
    by: alex
    at: 2026-12-15T19:09:42Z
  value: 150
  by: planner-S-0968
  at: 2026-12-15T19:16:11Z
forecast:
  duration: 2h
  delivery: 2026-12-15T21:40:00Z
  basis: flai forecast's 1h3m (median 118 s per unit over 229 done large improvement stories on claude-opus-5-5, size 32) raised to 2h for new local-time code in flai serve and a close-out that runs both sub-projects' tiers
  by: planner-S-0968
  at: 2026-12-15T19:16:11Z
---
# S-0968 Change the orchestrator's chron format to a duration frequency

## Goal

Presently, the Orchestrator takes a chron string for scheduling that is opaque and unfamiliar to most people who don't memorize esoteric string formats.

Instead, we should allow the same type of duration notation that we currently accept in other places (m - minute, h - hour, d - day, w - week). If the operator wants quiet periods (to control cost), there should be a secondary input that takes a span of times (in their local time) when the orchestrator should go dormant.

The backend can translate these into a cron schedule format if desired/needed.

## Acceptance criteria
- [x] The orchestrator takes a duration based specifier for schedule frequency rather than a cron job
- [x] The orchestrator takes a time span in local time (24h format) during which the orchestrator should not be "woken" up to allow operators the opportunity to control cost.

## Tasks
- T-4096 Record the decision on the orchestrator's schedule frequency and quiet hours in an ADR
- T-4097 Read orchestration.schedule as a frequency and add orchestration.quiet_hours to the manifest and its settings
- T-4098 Hold the orchestrator's starts in flai serve during orchestration.quiet_hours
- T-4099 Edit the orchestrator's schedule frequency and quiet hours on the dashboard's Orchestrator page
- T-4100 Document the orchestrator's schedule frequency and quiet hours for operators, users, and builders

## Notes

### Planning

Touches:

- `flaiover/src` and `flai/cmd`: declared by the operator, kept. Both are folders. The tasks name the files under them (`flai/cmd/manifest.go` and five files under `flaiover/src`), and those narrow the story's claim (ADR-0096).
- `design/adrs`: a folder, kept on purpose. The story adds one ADR. `flai adr new` gives it a number when it is written, so no task can name the file yet. `design/adrs/README.md` is the generated index.
- `flai/internal/cron/cron.go`, `flai/internal/manifest/manifest_strategic.go`, `manifest_accept.go`, `settings.go`, and their tests: layout. `orchestration.schedule` is parsed by `Orchestration.OrchestrationSchedule` into a `cron.Schedule`. `Orchestration.Errors` validates it, and the settings catalog gives it the kind `cron`.
- `flai/cmd/manifest.go`: layout. The help text of `flai manifest set` describes each kind, and `docs/users/flai-reference.md` is generated from it.
- `flai/internal/serve/orchestrate.go`, `orchestrate_reasons.go`, and their tests: layout. `gather` decides when the schedule comes round, and the reason queue decides when a run starts.
- The five `flaiover/src` files: layout. `settings.ts` holds `StrategicKind`, and `StrategicSettings.svelte` draws one input per kind on the Orchestrator page.
- `design/components/flaiover/src/lib/components/StrategicSettings.examples.json`: design. It keeps the component's examples in step with its props.
- Docs and design: design. These name `orchestration.schedule` as a cron expression: `docs/operators/settings.md`, `docs/operators/index.md`, `docs/users/flai.md`, `docs/users/flai-reference.md`, `design/system/project-manifest.md`, `design/system/strategic-agents.md`, and `design/system/flaiover-dashboard.md`. `docs/users/flaiover.md` covers editing a strategic agent's settings.
- Co-change (`flai touches suggest`): its top paths are the hub documents above. The host API's `writes.go` is not touched: `settings.manifest` passes a text kind through as typed.

Forecast: `flai forecast` first gave 4m from size 4: 2 criteria and the 2 declared touches. That figure is too low, and the forecast is taken again with the touches above.

Cost of delay: `flai cod` gives 150.00 USD a week. That is the operator's input of 1h lost per 168h cycle at the 150 USD hour rate, one cycle a week. It stands as computed.

### Accepted by the orchestrator

- Verified: e2e73a33196956141e0a6f2ff6a64520cc4829c1
- At: 2026-12-15T20:17:02Z

Verdict: Both acceptance criteria are met at e2e73a33196956141e0a6f2ff6a64520cc4829c1, with no convention broken and no blocking defect.

- 1: flai/internal/cron/cron.go, flai/internal/cron/cron_test.go, flai/internal/manifest/manifest_strategic.go, flai/internal/manifest/settings.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_reasons.go, flai/cmd/manifest.go, flaiover/src/lib/settings.ts, flaiover/src/lib/components/StrategicSettings.svelte, docs/operators/settings.md
- 2: flai/internal/cron/span.go, flai/internal/cron/span_test.go, flai/internal/manifest/manifest_strategic.go, flai/internal/manifest/manifest_accept.go, flai/internal/manifest/settings.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_quiet_test.go, flaiover/src/lib/settings.ts, flaiover/src/lib/components/StrategicSettings.svelte, docs/operators/settings.md
