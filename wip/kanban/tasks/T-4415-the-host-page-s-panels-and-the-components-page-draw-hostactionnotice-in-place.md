---
id: T-4415
type: task
nature: improvement
title: The Host page's panels and the Components page draw HostActionNotice in place of flai serve enable
status: done
parent: S-1037
owner: alex
created: 2026-12-23T03:56:29Z
updated: 2026-12-24T17:05:50Z
transitions:
  - to: ready
    at: 2026-12-24T16:58:40Z
    by: agent-S-1037
  - to: in-progress
    at: 2026-12-24T16:58:40Z
    by: agent-S-1037
  - to: done
    at: 2026-12-24T17:05:50Z
    by: agent-S-1037
stream: S-1037
tags: [dashboard]
touches: [flaiover/src/lib/components/HostCleanup.svelte, flaiover/src/lib/components/HostCleanup.svelte.test.ts, flaiover/src/lib/components/HostProcesses.svelte, flaiover/src/lib/components/HostProcesses.svelte.test.ts, flaiover/src/lib/components/HostPanel.svelte, flaiover/src/lib/components/HostPanel.svelte.test.ts, flaiover/src/lib/components/HostAddresses.svelte, flaiover/src/lib/components/HostAddresses.svelte.test.ts, flaiover/src/routes/design/components/+page.svelte, flaiover/src/routes/design/components/components.svelte.test.ts]
after: [T-4414]
usage:
  source: log
  seconds: 430
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 229
      output: 21707
      cache_read: 4506525
      cache_write: 110434
      cost: 2.0471
---
# T-4415 The Host page's panels and the Components page draw HostActionNotice in place of flai serve enable

## Work

Criterion 2, the Host and Components pages, rows C6, C10–C13, C51, and C53. It waits for T-4414 only because two flaiover tasks do not share a layer (D-0732); it draws T-4413's component.

- `HostCleanup.svelte` (host, C10), `HostProcesses.svelte` (host, C11), `HostPanel.svelte` (dashboard, C12), `HostAddresses.svelte` (dashboard, C13), and `routes/design/components/+page.svelte` (components, C6): `HostActionNotice.svelte` in place of the command.
- `HostPanel.svelte`'s `waitForReconnect` (C51) and `HostProcesses.svelte`'s `waitForReconnect`, `upgrade`, and `setAutostart` (C53): in place of "`flai dashboard status`, or `flai host status` / `flai host autostart status`, on the host says more", point to what the Host page shows of that status, naming no command.
- Leave what stays in a shell as it is: `HostPanel.svelte`'s `sudo kill` and `sudo ss` for a held port (ADR-0267), `HostProcesses.svelte`'s `flai host start` (ADR-0029), and `HostPanel.svelte`'s `flai config set dashboard.tag` (a gap under I-0485).

## Done when

- Each component's test finds **Turn on** and no `flai serve enable` text; no test finds `flai dashboard status` or `flai host status`.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Revised by agent-S-1037: C51 and C53 are this story's (criterion 3 and the inventory).
