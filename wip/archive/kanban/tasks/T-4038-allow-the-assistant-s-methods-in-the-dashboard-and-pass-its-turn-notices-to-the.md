---
id: T-4038
type: task
nature: feature
title: Allow the assistant's methods in the dashboard and pass its turn notices to the tabs following the project
status: done
parent: S-0954
owner: alex
created: 2026-12-11T19:16:27Z
updated: 2026-12-13T02:19:03Z
transitions:
  - to: ready
    at: 2026-12-13T01:20:54Z
    by: agent-S-0954
  - to: in-progress
    at: 2026-12-13T02:04:29Z
    by: agent-S-0954
  - to: done
    at: 2026-12-13T02:19:03Z
    by: agent-S-0954
stream: S-0954
tags: [dashboard]
touches: [flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/events-socket.ts, flaiover/src/lib/server/events-socket.test.ts, flaiover/src/lib/events.ts, flaiover/src/lib/events.test.ts, flaiover/src/routes/api/agent/+server.ts]
after: [T-4036, T-4037]
usage:
  source: log
  seconds: 874
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1688
      output: 26547
      cache_read: 3944363
      cache_write: 272392
      cost: 2.8963
---
# T-4038 Allow the assistant's methods in the dashboard and pass its turn notices to the tabs following the project

## Work

T-4037 adds the five `assistant.*` methods to `REQUIRED_METHODS` in `flaiover/src/lib/server/agent.ts`. Make sure a flai without them is answered as too old, naming the flai release that brings them, as the dashboard does for its other required methods. Take flai serve's `assistant` notification in `agent.ts` and pass it to the tabs following the project through `events-socket.ts` as a message of type `assistant` with `conversation`, `step`, and `text` (ADR-0374 §3), and add the type to the client's `flaiover/src/lib/events.ts` so that a page can listen for it. Waits for T-4036 and T-4037, whose notice and methods it passes on.

## Done when

Tests cover the too-old answer for a flai without the methods and a notice reaching a subscribed tab, and the flaiover tiers, `flaiover-flai` among them, pass under `flai test` on the files.

## Notes
