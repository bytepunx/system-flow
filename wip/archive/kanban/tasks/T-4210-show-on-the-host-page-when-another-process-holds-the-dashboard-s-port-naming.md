---
id: T-4210
type: task
nature: improvement
title: Show on the Host page when another process holds the dashboard's port, naming the holder and how to free it
status: done
parent: S-0983
owner: alex
created: 2026-12-17T08:36:55Z
updated: 2026-12-17T16:47:40Z
transitions:
  - to: ready
    at: 2026-12-17T16:17:00Z
    by: agent-S-0983
  - to: in-progress
    at: 2026-12-17T16:17:00Z
    by: agent-S-0983
  - to: done
    at: 2026-12-17T16:47:40Z
    by: agent-S-0983
stream: S-0983
tags: [dashboard]
touches: [flaiover/src/routes/api/dashboard/+server.ts, flaiover/src/routes/api/dashboard/dashboard.test.ts, flaiover/src/lib/components/HostPanel.svelte, flaiover/src/lib/components/HostPanel.svelte.test.ts]
after: [T-4207]
usage:
  source: log
  seconds: 1840
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 37
      output: 14089
      cache_read: 2160053
      cache_write: 94227
      cost: 1.2588
---
# T-4210 Show on the Host page when another process holds the dashboard's port, naming the holder and how to free it

## Work

`flai dashboard status --json` already gives `state` and, when another process holds the port, `port_holder` (ADR-0267). The dashboard drops both: the type in `flaiover/src/routes/api/dashboard/+server.ts` has neither, and `HostPanel.svelte` shows a port-held dashboard as running. It waits for T-4207, whose ADR keeps freeing the port in a shell and says what the page shows instead.

- Carry `state` and `port_holder` through `/api/dashboard`.
- In `HostPanel.svelte`'s dashboard section, show a port-held dashboard as port held, not running. Name the holder's PID and its container address, and say that freeing it needs root: stop that process, or restart the Docker daemon, and the watch starts the dashboard again on its own.
- Tests: the route passes both fields through, and the panel shows port held with the holder, and running when `state` is running.

## Done when

- The Host page shows a port-held dashboard as port held, with its holder and the way to free it, as the tests show.
- `flai test` passes on the changed paths.

## Notes
