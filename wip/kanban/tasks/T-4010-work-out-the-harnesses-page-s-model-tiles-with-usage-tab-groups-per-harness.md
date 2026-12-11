---
id: T-4010
type: task
nature: feature
title: "Work out the Harnesses page's model: tiles with usage, tab groups per harness type, and the changes it sends"
status: backlog
parent: S-0948
owner: alex
created: 2026-12-11T19:14:01Z
updated: 2026-12-11T19:14:01Z
transitions: []
stream: S-0948
tags: [dashboard]
touches: [flaiover/src/lib/harnesses.ts, flaiover/src/lib/harnesses.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts, flaiover/src/routes/api/settings/+server.ts, flaiover/src/lib/server/agent.ts]
---
# T-4010 Work out the Harnesses page's model: tiles with usage, tab groups per harness type, and the changes it sends

## Work

Write `flaiover/src/lib/harnesses.ts`: from `settings.get`'s harnesses, `used_by`, and agents, the tiles (name, enabled, `used/total`, the tooltip's agent names), the tab groups each harness type takes and the fields in each, and the change each action sends (add, save, enable, disable, clone, remove, test). Add the harness change kinds to `settings.ts` and the API route, and `settings.harness_test` to the method allow-list in `flaiover/src/lib/server/agent.ts`. First layer: the page builds on it.

## Done when

`harnesses.test.ts` and `settings.test.ts` cover the tiles, the groups for each type, and each change, and the flaiover tiers pass under `flai test` on the files.

## Notes
