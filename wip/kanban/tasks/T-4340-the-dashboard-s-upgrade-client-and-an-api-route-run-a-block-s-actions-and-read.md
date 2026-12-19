---
id: T-4340
type: task
nature: feature
title: The dashboard's upgrade client and an API route run a block's actions and read its conversation
status: backlog
parent: S-1022
owner: alex
created: 2026-12-19T19:44:28Z
updated: 2026-12-19T19:44:28Z
transitions: []
stream: S-1022
tags: [dashboard]
touches: [flaiover/src/routes/api/upgrade/block/+server.ts, flaiover/src/lib/upgrade.ts, flaiover/src/lib/upgrade.test.ts, flaiover/src/lib/server/repo.ts]
---
# T-4340 The dashboard's upgrade client and an API route run a block's actions and read its conversation

## Work

Type a block's conversation and settled state in `flaiover/src/lib/upgrade.ts` as S-1021's `upgrade.file` answers them, with the actions each block class allows. Add `flaiover/src/routes/api/upgrade/block/+server.ts`, a POST that runs `upgrade.block` through `flaiover/src/lib/server/repo.ts`, passing flai's refusals through verbatim. Test the types' mapping and the route. It waits for no task: it builds on S-1020's client and S-1021's methods.

## Done when

The route runs each action against a mocked host, and each block class maps to the actions it allows, under tests.

## Notes
