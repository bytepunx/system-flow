---
id: T-4415
type: task
nature: improvement
title: The Host page's panels and the Components page draw HostActionNotice in place of flai serve enable
status: backlog
parent: S-1037
owner: alex
created: 2026-12-23T03:56:29Z
updated: 2026-12-23T03:56:29Z
transitions: []
stream: S-1037
tags: [dashboard]
touches: [flaiover/src/lib/components/HostCleanup.svelte, flaiover/src/lib/components/HostCleanup.svelte.test.ts, flaiover/src/lib/components/HostProcesses.svelte, flaiover/src/lib/components/HostProcesses.svelte.test.ts, flaiover/src/lib/components/HostPanel.svelte, flaiover/src/lib/components/HostPanel.svelte.test.ts, flaiover/src/lib/components/HostAddresses.svelte, flaiover/src/lib/components/HostAddresses.svelte.test.ts, flaiover/src/routes/design/components/+page.svelte, flaiover/src/routes/design/components/components.svelte.test.ts]
after: [T-4413]
---
# T-4415 The Host page's panels and the Components page draw HostActionNotice in place of flai serve enable

## Work

Criterion 2, the Host and Components pages. It waits for T-4413, whose component it draws.

- `HostCleanup.svelte` (about lines 230–231), `HostProcesses.svelte` (599–601), `HostPanel.svelte` (417–418), `HostAddresses.svelte` (27), and `routes/design/components/+page.svelte` (72 and 490): `HostActionNotice.svelte` in place of the command.
- Leave what stays in a shell as it is: `HostPanel.svelte`'s `sudo kill` and `sudo ss` for a held port (ADR-0267). Leave `HostProcesses.svelte`'s `flai host start` and `HostPanel.svelte`'s `flai config set dashboard.tag` to S-1030's place for them.

## Done when

- Each component's test finds **Turn on** and no `flai serve enable` text.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
