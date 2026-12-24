---
id: T-4429
type: task
nature: improvement
title: The settings page draws Move the checks and Clear the checks in place of the commands
status: backlog
parent: S-1040
owner: alex
created: 2026-12-23T03:59:34Z
updated: 2026-12-23T06:29:55Z
transitions: []
stream: S-1040
tags: [dashboard]
touches: [flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4427]
---
# T-4429 The settings page draws Move the checks and Clear the checks in place of the commands

## Work

Criterion 3. It waits for T-4427, whose methods the buttons run.

- `lib/settings.ts` (about lines 146–147) builds the command text that `SettingsPanel.svelte` shows (about lines 553–554). Build actions instead, and draw them with S-1032's `Actions.svelte`. Show the outcome and reload the panel's state after it.

## Done when

- Tests in `settings.test.ts` and `SettingsPanel.svelte.test.ts` find both buttons and no `flai serve checks` text.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
