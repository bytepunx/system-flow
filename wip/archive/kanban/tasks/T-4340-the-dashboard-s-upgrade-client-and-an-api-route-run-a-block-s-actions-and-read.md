---
id: T-4340
type: task
nature: feature
title: The dashboard's upgrade client and an API route run a block's actions and read its conversation
status: done
parent: S-1022
owner: alex
created: 2026-12-19T19:44:28Z
updated: 2026-12-20T07:35:09Z
transitions:
  - to: ready
    at: 2026-12-20T07:26:42Z
    by: agent-S-1022
  - to: in-progress
    at: 2026-12-20T07:26:43Z
    by: agent-S-1022
  - to: done
    at: 2026-12-20T07:35:09Z
    by: agent-S-1022
stream: S-1022
tags: [dashboard]
touches: [flaiover/src/routes/api/upgrade/block/+server.ts, flaiover/src/routes/api/upgrade/upgrade.test.ts, flaiover/src/lib/upgrade.ts, flaiover/src/lib/upgrade.test.ts, flaiover/src/lib/server/repo.ts, flaiover/src/lib/components/UpgradeFile.svelte, flaiover/src/lib/components/UpgradeFile.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeFile.examples.json, design/components/flaiover/src/lib/components/UpgradeRail.examples.json]
usage:
  source: log
  seconds: 506
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 78
      output: 33868
      cache_read: 5965833
      cache_write: 144481
      cost: 2.7763
---
# T-4340 The dashboard's upgrade client and an API route run a block's actions and read its conversation

## Work

Type a block's conversation and settled state in `flaiover/src/lib/upgrade.ts` as S-1021's `upgrade.file` answers them, with the actions each block class allows. Add `flaiover/src/routes/api/upgrade/block/+server.ts`, a POST that runs `upgrade.block` through `flaiover/src/lib/server/repo.ts`, passing flai's refusals through verbatim. Test the types' mapping and the route. It waits for no task: it builds on S-1020's client and S-1021's methods.

## Done when

The route runs each action against a mocked host, and each block class maps to the actions it allows, under tests.

## Notes
