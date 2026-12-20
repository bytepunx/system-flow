---
id: T-4342
type: task
nature: feature
title: UpgradeFile places a block beneath each deep pink, red, or orange run and shows settled lines in gold
status: done
parent: S-1022
owner: alex
created: 2026-12-19T19:44:38Z
updated: 2026-12-20T08:02:36Z
transitions:
  - to: ready
    at: 2026-12-20T07:46:57Z
    by: agent-S-1022
  - to: in-progress
    at: 2026-12-20T07:46:58Z
    by: agent-S-1022
  - to: done
    at: 2026-12-20T08:02:36Z
    by: agent-S-1022
stream: S-1022
tags: [dashboard]
touches: [flaiover/src/lib/components/UpgradeFile.svelte, flaiover/src/lib/components/UpgradeFile.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeFile.examples.json, flaiover/src/lib/components/UpgradeRail.svelte, flaiover/src/lib/components/UpgradeRail.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeRail.examples.json, flaiover/src/lib/components/UpgradeBlock.svelte, flaiover/src/lib/upgrade.ts, flaiover/src/lib/upgrade.test.ts, flaiover/src/routes/template-upgrade/+page.svelte, flaiover/src/routes/template-upgrade/template-upgrade.svelte.test.ts, flaiover/src/routes/api/upgrade/+server.ts, flaiover/src/routes/api/upgrade/upgrade.test.ts]
after: [T-4341]
usage:
  source: log
  seconds: 938
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 129
      output: 55638
      cache_read: 9800697
      cache_write: 237353
      cost: 4.5609
---
# T-4342 UpgradeFile places a block beneath each deep pink, red, or orange run and shows settled lines in gold

## Work

In `UpgradeFile.svelte`, place an `UpgradeBlock` beneath each run of deep pink, red, or orange lines, show a settled block's lines in gold, and redraw a block's lines when the merger rewrites them, following `flai serve`'s notifications. Add a file with blocks to its examples, and tests for a block beneath each class and for the gold settled state. It waits for T-4341, whose component it places.

## Done when

A file in view shows a block beneath each deep pink, red, and orange run and gold settled lines, its examples cover blocks, and its tests pass.

## Notes
