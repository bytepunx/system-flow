---
id: T-4010
type: task
nature: feature
title: "Work out the Harnesses page's model: tiles with usage, tab groups per harness type, and the changes it sends"
status: done
parent: S-0948
owner: alex
created: 2026-12-11T19:14:01Z
updated: 2026-12-12T22:04:21Z
transitions:
  - to: ready
    at: 2026-12-12T21:51:04Z
    by: agent-S-0948
  - to: in-progress
    at: 2026-12-12T21:51:04Z
    by: agent-S-0948
  - to: done
    at: 2026-12-12T22:04:21Z
    by: agent-S-0948
stream: S-0948
tags: [dashboard]
touches: [flaiover/src/lib/harnesses.ts, flaiover/src/lib/harnesses.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts, flaiover/src/routes/api/settings/+server.ts]
usage:
  source: log
  seconds: 797
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 126
      output: 642
      cache_read: 8881331
      cache_write: 227367
      cost: 3.6523
---
# T-4010 Work out the Harnesses page's model: tiles with usage, tab groups per harness type, and the changes it sends

## Work

Write `flaiover/src/lib/harnesses.ts`: from `settings.get`'s harnesses, `used_by`, and agents, the tiles (name, enabled, `used/total`, the tooltip's agent names), the tab groups each harness type takes and the fields in each, and the change each action sends (add, save, enable, disable, clone, remove, test). Add the harness change kinds to `settings.ts` and the API route. `settings.harness_test` is already in the method allow-list in `flaiover/src/lib/server/agent.ts` (S-0946), so that file is not touched. First layer: the page builds on it.

## Done when

`harnesses.test.ts` and `settings.test.ts` cover the tiles, the groups for each type, and each change, and the flaiover tiers pass under `flai test` on the files.

## Notes
