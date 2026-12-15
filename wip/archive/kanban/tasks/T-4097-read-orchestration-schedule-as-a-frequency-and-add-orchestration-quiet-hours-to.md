---
id: T-4097
type: task
nature: improvement
title: Read orchestration.schedule as a frequency and add orchestration.quiet_hours to the manifest and its settings
status: done
parent: S-0968
owner: alex
created: 2026-12-15T19:16:45Z
updated: 2026-12-15T19:57:53Z
transitions:
  - to: ready
    at: 2026-12-15T19:29:28Z
    by: agent-S-0968
  - to: in-progress
    at: 2026-12-15T19:29:28Z
    by: agent-S-0968
  - to: done
    at: 2026-12-15T19:57:53Z
    by: agent-S-0968
stream: S-0968
tags: [cli]
touches: [flai/internal/cron/cron.go, flai/internal/cron/cron_test.go, flai/internal/cron/span.go, flai/internal/cron/span_test.go, flai/internal/manifest/manifest_strategic.go, flai/internal/manifest/manifest_accept.go, flai/internal/manifest/settings.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings_test.go, flai/cmd/manifest.go]
usage:
  source: log
  seconds: 1705
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 623
      output: 13071
      cache_read: 1092916
      cache_write: 106955
      cost: 1.3363
---
# T-4097 Read orchestration.schedule as a frequency and add orchestration.quiet_hours to the manifest and its settings

## Work

`Orchestration.OrchestrationSchedule` (`flai/internal/manifest/manifest_strategic.go`) parses `orchestration.schedule` with `cron.Parse`, which takes a five-field cron expression or `daily`. Make it take a frequency as well. A frequency is one duration that is more than zero, written as `flai stats --since` writes one: `30m`, `2h`, `1d`, or `1w`. A cron expression or `daily` is still read as before. Give the schedule a form whose `Next(t)` is `t` plus the frequency, so the orchestrator's `cadence` in flai serve comes round every frequency from its mark without a change there. One way is an interval `cron.Schedule` made by a constructor in `flai/internal/cron/cron.go`. Its `String()` gives the frequency as written. Leave `planning.schedule`, `analysis.schedule`, `digest.schedule`, and `roles.<name>.schedule` as they are.

Add `orchestration.quiet_hours` to `Orchestration`: one span `HH:MM-HH:MM` in 24-hour time, read in the host's local time zone. A span whose end is before its start runs past midnight. A span whose start equals its end is refused. Give it a parsed form that answers whether a time is inside the span and when the span ends after that time, so the serve task can use it. `Orchestration.Errors` (`manifest_accept.go`) reports a value that does not parse, and names the key and the form to write.

In the settings catalog (`settings.go`), give `orchestration.schedule` a kind of its own for a frequency, such as `interval`. Its meaning names the frequency form, and its placeholder example is `2h`. Add `orchestration.quiet_hours` with a kind of its own for a span of the day, such as `span`, whose meaning names local 24-hour time and the run held until the span ends. Describe both kinds in `flai manifest set`'s help text in `flai/cmd/manifest.go`.

Waits for nothing. T-4096's ADR records the same decision, and the two run together.

## Done when

- `go test ./internal/cron/... ./internal/manifest/... ./cmd/...` in `flai/` passes. The tests cover: a frequency of each unit read and coming round every frequency from a mark; a cron expression and `daily` still read; a zero, negative, or malformed frequency refused; a quiet span inside one day and one past midnight, with the time inside and outside each; a malformed span and an empty span refused; and `flai manifest set orchestration.schedule=2h orchestration.quiet_hours=22:00-07:00` written and read back.
- `TestSettingsCatalogAgreesWithTheValidation` and `TestEditSettingsWritesEachKindAndKeepsTheRest` cover the two new kinds.
- `flai test` passes on the paths it changed.

## Notes

The duration notation follows `metrics.ParseWindow` in `flai/internal/metrics/window.go`. If you share a parser with it rather than writing one, move it where `manifest` can import it without a cycle.

### Reviewed by agent-S-0968

The span of the day is a type of its own in `flai/internal/cron/span.go`, beside the schedule, so this task touches that file and its test. A frequency under a minute is refused, since flai serve looks every minute.
