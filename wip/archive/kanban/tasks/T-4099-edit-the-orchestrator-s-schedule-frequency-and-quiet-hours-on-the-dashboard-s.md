---
id: T-4099
type: task
nature: improvement
title: Edit the orchestrator's schedule frequency and quiet hours on the dashboard's Orchestrator page
status: done
parent: S-0968
owner: alex
created: 2026-12-15T19:17:03Z
updated: 2026-12-15T19:59:55Z
transitions:
  - to: ready
    at: 2026-12-15T19:58:02Z
    by: agent-S-0968
  - to: in-progress
    at: 2026-12-15T19:58:02Z
    by: agent-S-0968
  - to: done
    at: 2026-12-15T19:59:55Z
    by: agent-S-0968
stream: S-0968
tags: [dashboard]
touches: [flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts, flaiover/src/lib/components/StrategicSettings.svelte, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, flaiover/src/routes/workflow/orchestrator/orchestrator.svelte.test.ts, design/components/flaiover/src/lib/components/StrategicSettings.examples.json]
after: [T-4097]
usage:
  source: log
  seconds: 113
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 341
      output: 7160
      cache_read: 598635
      cache_write: 58584
      cost: 0.732
---
# T-4099 Edit the orchestrator's schedule frequency and quiet hours on the dashboard's Orchestrator page

## Work

The Orchestrator page mounts `StrategicSettings` with `block="orchestration"`. That component draws one input per setting by the kind flai's catalog gives it. Add the two kinds T-4097 adds to `StrategicKind` in `flaiover/src/lib/settings.ts`, and draw them in `StrategicSettings.svelte`:

- The schedule frequency is a text input with the placeholder `2h`. Next to it, a line says it takes minutes, hours, days, or weeks: `30m`, `2h`, `1d`, or `1w`. It shows no cron example.
- The quiet hours take a start time and an end time in 24-hour time, as two `type="time"` inputs or one text input with the placeholder `22:00-07:00`. Next to them, a line says the times are the host's local time and that a span may run past midnight. Send the value as `HH:MM-HH:MM`, and clear both fields to unset it.

`strategicChange` sends a text kind as typed. Keep that path for both kinds, so `settings.manifest` and `flai manifest set` judge the value and the page shows flai's refusal in its words. Add examples for the two kinds to `StrategicSettings.examples.json`, so the component's examples stay in step with its props.

Waits for T-4097: the page draws the kinds and the meanings that flai's settings catalog gives, and T-4097 adds them.

## Done when

- The vitest tests of `settings.test.ts`, `StrategicSettings.svelte.test.ts`, and `orchestrator.svelte.test.ts` pass. They cover the frequency input sent as typed, the quiet hours sent as `HH:MM-HH:MM` and cleared to unset, and flai's refusal shown.
- `orchestrator.svelte.test.ts`'s list of the block's settings names `orchestration.schedule` and `orchestration.quiet_hours`.
- `flai test` passes on the paths it changed, `svelte-check` and `components.examples` among them.

## Notes

`flaiover/src/lib/server` and the host API need no change: `settings.manifest` passes a text kind through to `flai manifest set` (`flai/internal/hostapi/settings.go`, `settingArg`).
