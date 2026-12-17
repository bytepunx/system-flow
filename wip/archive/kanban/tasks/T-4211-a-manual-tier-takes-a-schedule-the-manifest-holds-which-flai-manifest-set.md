---
id: T-4211
type: task
nature: improvement
title: A manual tier takes a schedule the manifest holds, which flai manifest set writes and flai check validates
status: done
parent: S-0985
owner: alex
created: 2026-12-17T08:36:58Z
updated: 2026-12-17T13:07:07Z
transitions:
  - to: ready
    at: 2026-12-17T12:49:03Z
    by: agent-S-0985
  - to: in-progress
    at: 2026-12-17T12:49:03Z
    by: agent-S-0985
  - to: done
    at: 2026-12-17T13:07:07Z
    by: agent-S-0985
stream: S-0985
tags: [flai]
touches: [flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_tests.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, docs/operators/settings.md]
after: [T-4209]
usage:
  source: log
  seconds: 1084
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 305
      output: 26954
      cache_read: 4828489
      cache_write: 195606
      cost: 2.6153
---
# T-4211 A manual tier takes a schedule the manifest holds, which flai manifest set writes and flai check validates

## Work

Build ADR-0391 § 1. Add `test_schedules` to `Manifest` in `flai/internal/manifest/manifest.go`: a top-level map from a manual tier's name to its schedule, a five-field cron expression in UTC or `daily`, read by `cron.Parse`. `TestErrors` in `manifest_tests.go` reports, as `manifest.tests`, an entry whose tier is not in `tests:`, whose tier is not `manual`, and whose schedule does not parse.

Add the pattern key `test_schedules.<tier>` to the settings catalog in `flai/internal/manifest/settings.go`, modelled on `roleScheduleSetting` (`roles.<name>.schedule`), so `flai manifest set test_schedules.gateway="0 6 * * 1"` writes one entry and the dashboard's `settings.manifest` write takes it; an empty value removes the entry, and an emptied map is left out of the file. Give the key its row in `docs/operators/settings.md`: `TestSettingsIndex` fails on a key with no row. Give the manifest a reader, `ManualSchedules() (map[string]cron.Schedule, error)` or the like, that T-4214's scheduler and T-4216's listing call: each manual tier that has an entry, with its parsed schedule.

It waits for T-4209, whose ADR decides the key. It runs beside T-4221, which touches none of these files.

## Done when

- `flai manifest set test_schedules.<tier>=<schedule>` writes the key, a test reads it back, and an empty value removes it.
- `TestErrors` refuses an entry on a tier that is not manual, on a tier that is not there, and one that does not parse, each with a test.
- `docs/operators/settings.md` has the key's row, and `TestSettingsIndex` passes.
- `flai test` passes on the paths changed.

## Notes
