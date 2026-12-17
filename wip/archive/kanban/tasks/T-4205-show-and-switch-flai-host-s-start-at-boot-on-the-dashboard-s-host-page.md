---
id: T-4205
type: task
nature: feature
title: Show and switch flai host's start at boot on the dashboard's Host page
status: done
parent: S-0986
owner: alex
created: 2026-12-17T08:36:05Z
updated: 2026-12-17T12:55:19Z
transitions:
  - to: ready
    at: 2026-12-17T12:46:32Z
    by: agent-S-0986
  - to: in-progress
    at: 2026-12-17T12:46:33Z
    by: agent-S-0986
  - to: done
    at: 2026-12-17T12:55:19Z
    by: agent-S-0986
stream: S-0986
tags: [flaiover, host]
touches: [flaiover/src/routes/api/host/+server.ts, flaiover/src/routes/api/host/host.test.ts, flaiover/src/lib/components/HostProcesses.svelte, flaiover/src/lib/components/HostProcesses.svelte.test.ts, design/system/flaiover-dashboard.md]
after: [T-4201, T-4203]
usage:
  source: log
  seconds: 526
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 68
      output: 24569
      cache_read: 4273300
      cache_write: 141450
      cost: 2.2028
---
# T-4205 Show and switch flai host's start at boot on the dashboard's Host page

## Work

Give the Host page a switch for starting flai host at boot. It waits for T-4201, the host API method it calls, and T-4203, the `autostart` field of `flai host status` it reads.

- `flaiover/src/lib/server/agent.ts`: add `host.autostart` to the host methods the dashboard may call.
- `flaiover/src/routes/api/host/+server.ts`: GET passes on `autostart` from `host.status`; POST takes `{ autostart: boolean }` and calls `host.autostart`, gated by the `host` host action as `host.process` is.
- `flaiover/src/lib/components/HostPanel.svelte`: show whether flai host starts when the machine starts, the refusal's reason where the platform has no service manager, and a switch while the `host` host action is on.
- Tests in `flaiover/src/routes/api/host/host.test.ts` and `HostPanel.svelte.test.ts`: the read, the switch on and off, the refusal, and the switch hidden with the host action off.
- Describe the switch in the Host page's section of `design/system/flaiover-dashboard.md`.

## Done when

- `flai test` on the changed files passes, the `flaiover-lint`, `vitest`, `svelte-check`, and `design-routes` tiers among them.
- The Host page shows the state from `flai host status`, and its switch calls `host.autostart`.

## Notes
