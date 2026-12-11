---
id: T-4038
type: task
nature: feature
title: Allow the assistant's methods in the dashboard and pass its turn notices to the tabs following the project
status: backlog
parent: S-0954
owner: alex
created: 2026-12-11T19:16:27Z
updated: 2026-12-11T19:16:27Z
transitions: []
stream: S-0954
tags: [dashboard]
touches: [flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/events-socket.ts]
after: [T-4036, T-4037]
---
# T-4038 Allow the assistant's methods in the dashboard and pass its turn notices to the tabs following the project

## Work

Add the `assistant.*` methods to the dashboard's allow-list in `flaiover/src/lib/server/agent.ts`, answering a flai without them as too old with the release that brings them, and pass flai serve's assistant notices to the tabs following the project through `events-socket.ts`. Waits for T-4036 and T-4037, whose notices and methods it passes on.

## Done when

Tests cover the allow-list, the too-old answer, and a notice reaching a subscribed tab, and the flaiover tiers, `flaiover-flai` among them, pass under `flai test` on the files.

## Notes
