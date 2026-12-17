---
id: T-4211
type: task
nature: improvement
title: A manual tier takes a schedule the manifest holds, which flai manifest set writes and flai check validates
status: backlog
parent: S-0985
owner: alex
created: 2026-12-17T08:36:58Z
updated: 2026-12-17T08:37:15Z
transitions: []
stream: S-0985
tags: [flai]
touches: [flai/internal/manifest/manifest_tests.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, docs/operators/settings.md]
after: [T-4209]
---
# T-4211 A manual tier takes a schedule the manifest holds, which flai manifest set writes and flai check validates

## Work

Add the schedule key T-4209's ADR decides, in the form it gives. A five-field cron expression in UTC or `daily` parses through `cron.Parse`. A schedule on a tier that is not `manual`, or on a tier that does not exist, is a `manifest.tests` error from `TestErrors`. A schedule that does not parse is one too.

Add the key to the settings catalog in `flai/internal/manifest/settings.go`, so `flai manifest set` writes it and the dashboard's `settings.manifest` write takes it. Model it on `roles.<name>.schedule` if the ADR chose a setting. Give it its row in `docs/operators/settings.md`: `TestSettingsIndex` fails on a key with no row. Give the manifest a reader that T-4214's scheduler calls, which answers each manual tier with its parsed schedule.

It waits for T-4209, whose ADR decides the key's place and form.

## Done when

- `flai manifest set` writes the key, and a test reads it back.
- `TestErrors` refuses a schedule on a tier that is not manual, on a tier that is not there, and one that does not parse, each with a test.
- `docs/operators/settings.md` has the key's row, and `TestSettingsIndex` passes.
- `flai test` passes on the paths changed.

## Notes
