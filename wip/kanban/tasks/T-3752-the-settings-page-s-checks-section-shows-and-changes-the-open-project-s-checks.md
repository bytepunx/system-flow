---
id: T-3752
type: task
nature: improvement
title: The settings page's checks section shows and changes the open project's checks and time limit
status: backlog
parent: S-0887
owner: alex
created: 2026-12-08T03:16:41Z
updated: 2026-12-08T03:16:41Z
transitions: []
stream: S-0887
tags: [flaiover]
touches: [flaiover/src/lib/settings.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/routes/api/settings/+server.ts, flaiover/src/routes/api/settings/settings.test.ts, flaiover/src/lib/server/writes.test.ts]
---
# T-3752 The settings page's checks section shows and changes the open project's checks and time limit

## Work

- In `flaiover/src/lib/settings.ts`, move `check` and `checks_timeout` from `HOSTWIDE` to `PER_PROJECT`, and type the host's answer as `settings.get` gives it after S-0885: each project's checks and timeout, its manifest's `checks:`, and which applies.
- In `flaiover/src/lib/components/SettingsPanel.svelte`, make the `section-checks` form show the open project's checks and time limit beside its manifest's, say which applies, and write the add, clear, and time limit for that project.
- In `flaiover/src/routes/api/settings/+server.ts`, pass the project with `check` and `checks_timeout`.
- Tests: `SettingsPanel.svelte.test.ts` and `settings.test.ts` for the section and the route; `flaiover/src/lib/server/writes.test.ts`, which drives the built flai, for two projects whose checks differ, a write to one leaving the other as it was.

Waits for nothing in this story: it is the first layer. It shares no path with T-3753 and runs beside it.

## Done when

- The section shows and writes the open project's checks and time limit alone, and the tests prove it over two projects.
- `flai test` passes on the changed paths, svelte-check included.

## Notes
