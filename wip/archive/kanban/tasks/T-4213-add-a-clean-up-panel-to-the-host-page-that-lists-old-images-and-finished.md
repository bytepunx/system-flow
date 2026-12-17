---
id: T-4213
type: task
nature: improvement
title: Add a Clean up panel to the Host page that lists old images and finished stories' cache folders and removes them
status: done
parent: S-0983
owner: alex
created: 2026-12-17T08:37:07Z
updated: 2026-12-17T17:27:46Z
transitions:
  - to: ready
    at: 2026-12-17T17:17:44Z
    by: agent-S-0983
  - to: in-progress
    at: 2026-12-17T17:17:44Z
    by: agent-S-0983
  - to: done
    at: 2026-12-17T17:27:46Z
    by: agent-S-0983
stream: S-0983
tags: [dashboard]
touches: [flaiover/src/lib/server/agent.ts, flaiover/src/routes/api/prune/+server.ts, flaiover/src/routes/api/prune/prune.test.ts, flaiover/src/lib/components/HostCleanup.svelte, flaiover/src/lib/components/HostCleanup.svelte.test.ts, design/components/flaiover/src/lib/components/HostCleanup.examples.json, flaiover/src/lib/components/HostPanel.svelte, flaiover/src/lib/components/HostPanel.svelte.test.ts]
after: [T-4212, T-4210]
usage:
  source: log
  seconds: 602
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 106
      output: 40147
      cache_read: 6155181
      cache_write: 268504
      cost: 3.5869
---
# T-4213 Add a Clean up panel to the Host page that lists old images and finished stories' cache folders and removes them

## Work

Let the operator clear the leftovers from the dashboard. It waits for T-4212, whose methods the route calls, and for T-4210, which changes `HostPanel.svelte` first.

- `flaiover/src/lib/server/agent.ts`: list the two methods T-4212 adds among those the dashboard needs, as digest D-0612 asks.
- A route, `flaiover/src/routes/api/prune/+server.ts`: GET runs the read and POST the write, and a refusal for the host action off is passed on in flai's words.
- A component, `HostCleanup.svelte`, with its jsdom test and its examples under `design/components/`. It lists the flaiover images, the agent images, and the cache folders that would go, with their sizes, and a Remove button that runs the write, asks once to confirm, and lists what was removed. It shows nothing to remove when the list is empty, and says which host action turns the button on while it is off.
- Place the panel in `HostPanel.svelte`, below the dashboard section.

## Done when

- The Host page lists what `flai host prune --dry-run` would remove and removes it on the operator's confirmation, as the component's and the route's tests show.
- `flai test` passes on the changed paths, `components.examples` among them.

## Notes
