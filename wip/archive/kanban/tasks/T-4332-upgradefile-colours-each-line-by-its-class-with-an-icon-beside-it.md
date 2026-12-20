---
id: T-4332
type: task
nature: feature
title: UpgradeFile colours each line by its class with an icon beside it
status: done
parent: S-1020
owner: alex
created: 2026-12-19T19:43:48Z
updated: 2026-12-20T04:29:40Z
transitions:
  - to: ready
    at: 2026-12-20T04:13:41Z
    by: agent-S-1020
  - to: in-progress
    at: 2026-12-20T04:13:42Z
    by: agent-S-1020
  - to: done
    at: 2026-12-20T04:29:40Z
    by: agent-S-1020
stream: S-1020
tags: [dashboard]
touches: [flaiover/src/lib/components/UpgradeFile.svelte, flaiover/src/lib/components/UpgradeFile.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeFile.examples.json, flaiover/src/routes/layout.css, flaiover/src/lib/theme.test.ts]
after: [T-4331]
usage:
  source: log
  seconds: 958
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 162
      output: 58843
      cache_read: 10880123
      cache_write: 243252
      cost: 4.7866
---
# T-4332 UpgradeFile colours each line by its class with an icon beside it

## Work

Add `UpgradeFile.svelte`: a file's lines with line numbers, each coloured by its class with its icon beside it, contrast blue, green, deep pink, red, orange, and gold, as S-1015's ADR fixes them, in the light and dark themes with the dashboard's contrast; and its Accept button, showing the file's status. Use the design system's colour roles, adding tokens only through the token file if a colour has none. Write its examples file and tests for each class and for Accept's states. It waits for T-4330, whose types and class colours it uses.

## Done when

Every class renders in its colour and icon in both themes, Accept reflects the file's status, its examples pass `components.examples`, and its tests pass.

## Notes
