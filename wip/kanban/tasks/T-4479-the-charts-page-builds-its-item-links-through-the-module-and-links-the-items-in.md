---
id: T-4479
type: task
nature: improvement
title: The charts page builds its item links through the module and links the items in every table
status: backlog
parent: S-1055
owner: alex
created: 2026-12-23T05:56:47Z
updated: 2026-12-23T07:35:57Z
transitions: []
stream: S-1055
tags: [dashboard]
touches: ["flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts"]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 24
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 11
          output: 54
          cache_read: 383467
          cache_write: 29483
          cost: 0.1558
---
# T-4479 The charts page builds its item links through the module and links the items in every table

## Work

Every criterion. It waits for nothing in this story; the story waits for S-1048's module and `IdLink`.

- The page's `itemHref` gives way to the module's `idHref`, and the tables that link today keep their targets.
- `IdLink` for each item in the cost-of-delay order table and its left-out line, the most-revalidated stories per week in the rework table, the usage and cost tables, the timer table, and the completed items table. A joined list becomes one link per item with the same separators.

## Done when

- The page's test finds a link in each of those tables, and the rework stories table still links as before.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.

Revisited by planner-S-1055: the touches and `after` hold. The drift table (`drift-table`) links its stories with its own `resolve('/items/[id]', …)` call rather than `itemHref`. Criterion 1 of S-1055 moves that link onto the module too, with its target unchanged.
