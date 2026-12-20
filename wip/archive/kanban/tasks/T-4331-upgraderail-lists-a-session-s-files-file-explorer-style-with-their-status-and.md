---
id: T-4331
type: task
nature: feature
title: UpgradeRail lists a session's files, file-explorer style, with their status and class icons
status: done
parent: S-1020
owner: alex
created: 2026-12-19T19:43:44Z
updated: 2026-12-20T04:12:54Z
transitions:
  - to: ready
    at: 2026-12-20T04:08:22Z
    by: agent-S-1020
  - to: in-progress
    at: 2026-12-20T04:08:22Z
    by: agent-S-1020
  - to: done
    at: 2026-12-20T04:12:54Z
    by: agent-S-1020
stream: S-1020
tags: [dashboard]
touches: [flaiover/src/lib/components/UpgradeRail.svelte, flaiover/src/lib/components/UpgradeRail.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeRail.examples.json]
after: [T-4330]
usage:
  source: log
  seconds: 272
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 41
      output: 14708
      cache_read: 2719508
      cache_write: 60801
      cost: 1.1964
---
# T-4331 UpgradeRail lists a session's files, file-explorer style, with their status and class icons

## Work

Add `UpgradeRail.svelte`: a vertical rail of a session's files grouped by folder, file-explorer style, each with its status, pending or approved, an icon for each class of line it holds, and the file in view selected. Write its examples file and component tests for each status and the selection. It waits for T-4330, whose types and class icons it uses.

## Done when

The rail renders a session's files with their statuses and class icons, its examples pass `components.examples`, and its tests pass.

## Notes
