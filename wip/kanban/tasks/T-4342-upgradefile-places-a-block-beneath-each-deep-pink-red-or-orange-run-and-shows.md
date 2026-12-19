---
id: T-4342
type: task
nature: feature
title: UpgradeFile places a block beneath each deep pink, red, or orange run and shows settled lines in gold
status: backlog
parent: S-1022
owner: alex
created: 2026-12-19T19:44:38Z
updated: 2026-12-19T19:44:38Z
transitions: []
stream: S-1022
tags: [dashboard]
touches: [flaiover/src/lib/components/UpgradeFile.svelte, flaiover/src/lib/components/UpgradeFile.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeFile.examples.json]
after: [T-4341]
---
# T-4342 UpgradeFile places a block beneath each deep pink, red, or orange run and shows settled lines in gold

## Work

In `UpgradeFile.svelte`, place an `UpgradeBlock` beneath each run of deep pink, red, or orange lines, show a settled block's lines in gold, and redraw a block's lines when the merger rewrites them, following `flai serve`'s notifications. Add a file with blocks to its examples, and tests for a block beneath each class and for the gold settled state. It waits for T-4341, whose component it places.

## Done when

A file in view shows a block beneath each deep pink, red, and orange run and gold settled lines, its examples cover blocks, and its tests pass.

## Notes
