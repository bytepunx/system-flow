---
id: T-4475
type: task
nature: improvement
title: Host agent notices, the deployments page, host cleanup, and the settings panel link the story they name
status: backlog
parent: S-1054
owner: alex
created: 2026-12-23T05:56:30Z
updated: 2026-12-29T22:01:27Z
transitions: []
stream: S-1054
tags: [dashboard]
touches: [flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, flaiover/src/lib/components/HostCleanup.svelte, flaiover/src/lib/components/HostCleanup.svelte.test.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts]
---
# T-4475 Host agent notices, the deployments page, host cleanup, and the settings panel link the story they name

## Work

Criteria 1, 2, 3 (cleanup and settings), and 7. It waits for nothing in this story; the story waits for S-1048's `IdLink`.

- `HostAgentNotice.svelte`: the story an agent was started, failed, or ended for. S-1049 changes its reasons; this task changes these three lines.
- `routes/ops/deployments/+page.svelte`: the story whose deploy the limit refused, the story whose kluster job holds the lock, and each story in the limit line's holding and kept-from-review lists. So does the story of each kluster job the page names with `jobLine`: the last one, and those that wait or run. S-1050 changes its checks and deploy notices; this task changes these lines.
- `HostCleanup.svelte`: the story of a cache folder up for removal, and in the report of what was and was not removed. `SettingsPanel.svelte`: the story whose shared-path claim was checked.

## Done when

- Each test finds a link for the story it names.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
