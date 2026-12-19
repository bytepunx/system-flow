---
id: T-4331
type: task
nature: feature
title: UpgradeRail lists a session's files, file-explorer style, with their status and class icons
status: backlog
parent: S-1020
owner: alex
created: 2026-12-19T19:43:44Z
updated: 2026-12-19T19:43:44Z
transitions: []
stream: S-1020
tags: [dashboard]
touches: [flaiover/src/lib/components/UpgradeRail.svelte, flaiover/src/lib/components/UpgradeRail.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeRail.examples.json]
after: [T-4330]
---
# T-4331 UpgradeRail lists a session's files, file-explorer style, with their status and class icons

## Work

Add `UpgradeRail.svelte`: a vertical rail of a session's files grouped by folder, file-explorer style, each with its status, pending or approved, an icon for each class of line it holds, and the file in view selected. Write its examples file and component tests for each status and the selection. It waits for T-4330, whose types and class icons it uses.

## Done when

The rail renders a session's files with their statuses and class icons, its examples pass `components.examples`, and its tests pass.

## Notes
