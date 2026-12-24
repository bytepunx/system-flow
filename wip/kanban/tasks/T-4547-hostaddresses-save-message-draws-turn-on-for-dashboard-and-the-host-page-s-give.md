---
id: T-4547
type: task
nature: improvement
title: HostAddresses' save message draws Turn on for dashboard, and the Host page's give-up messages draw Check again, in place of text that points elsewhere
status: done
parent: S-1037
owner: alex
created: 2026-12-24T17:29:58Z
updated: 2026-12-24T17:35:49Z
transitions:
  - to: ready
    at: 2026-12-24T17:30:09Z
    by: agent-S-1037
  - to: in-progress
    at: 2026-12-24T17:30:10Z
    by: agent-S-1037
  - to: done
    at: 2026-12-24T17:35:49Z
    by: agent-S-1037
stream: S-1037
tags: [dashboard]
touches: [flaiover/src/lib/components/HostAddresses.svelte, flaiover/src/lib/components/HostAddresses.svelte.test.ts, flaiover/src/lib/components/HostPanel.svelte, flaiover/src/lib/components/HostPanel.svelte.test.ts, flaiover/src/lib/components/HostProcesses.svelte, flaiover/src/lib/components/HostProcesses.svelte.test.ts, docs/users/flaiover.md, design/system/flaiover-dashboard.md]
usage:
  source: log
  seconds: 339
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 146
      output: 13798
      cache_read: 2864709
      cache_write: 70201
      cost: 1.3013
---
# T-4547 HostAddresses' save message draws Turn on for dashboard, and the Host page's give-up messages draw Check again, in place of text that points elsewhere

## Work

The operator sent S-1037 back on TH-1637: "Criterion 2 must be met correctly - add the missing button/action link and do not simply change the text." T-4415 only reworded three places, and this task gives each one a button:

- `HostAddresses.svelte` (C13): after a save, while the dashboard host action is off, the save message draws `HostActionNotice` for `dashboard`, so Turn on is there. Before, the text only pointed to the Dashboard area above. Once Turn on passes, the area reads `/api/dashboard` again, and the message reads `RESTART`.
- `HostPanel.svelte` (C51) and `HostProcesses.svelte` (C53): when a reconnect, upgrade, or start-at-boot wait gives up, the message draws a **Check again** button. The button reads the host's status again and clears the message once the host answers. Before, the text said "reload this page".
- `docs/users/flaiover.md` and `design/system/flaiover-dashboard.md` say what the buttons do.

## Done when

- Each component's test clicks the new button (Turn on dashboard, or Check again) and finds what it does.
- `flai test` on the changed paths passes.

## Notes

Added by agent-S-1037 for TH-1637.
