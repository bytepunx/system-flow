---
id: T-4479
type: task
nature: improvement
title: The charts page builds its item links through the module and links the items in every table
status: done
parent: S-1055
owner: alex
created: 2026-12-23T05:56:47Z
updated: 2026-12-30T10:10:10Z
transitions:
  - to: ready
    at: 2026-12-30T10:05:41Z
    by: agent-S-1055
  - to: in-progress
    at: 2026-12-30T10:05:41Z
    by: agent-S-1055
  - to: done
    at: 2026-12-30T10:10:10Z
    by: agent-S-1055
stream: S-1055
tags: [dashboard]
touches: ["flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts"]
usage:
  source: log
  seconds: 269
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 18
      output: 3182
      cache_read: 988876
      cache_write: 25992
      cost: 0.4694
    - model: claude-sonnet-5-6
      input: 22
      output: 5563
      cache_read: 544220
      cache_write: 67964
      cost: 0.28
  strategic:
    - kind: orchestrator
      seconds: 36
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 11
          output: 54
          cache_read: 383467
          cache_write: 29483
          cost: 0.1558
        - model: claude-opus-5-6
          input: 6
          output: 43
          cache_read: 222284
          cache_write: 42825
          cost: 0.333
---
# T-4479 The charts page builds its item links through the module and links the items in every table

## Work

Every criterion. It waits for nothing in this story; the story waits for S-1048's module and `IdLink`.

- The page's `itemHref` gives way to the module's `idHref`, and the tables that link today keep their targets.
- `IdLink` for each item in the cost-of-delay order table and its left-out line, the most-revalidated stories per week in the rework table, the usage and cost tables, the timer table, and the completed items table. A joined list becomes one link per item with the same separators.

## Done when

- The page's test finds a link in each of those tables, and the rework stories table still links as before.
- Tests also cover the cases with no story to link: an order that leaves none out still says `none`, and a week with no repeated story still shows `-`, each with no link.
- Tests find that the drift table still links as before, and that the `usage-strategic` row links its item.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.

Revisited by planner-S-1055: the touches and `after` hold. The drift table (`drift-table`) links its stories with its own `resolve('/items/[id]', …)` call rather than `itemHref`. Criterion 1 of S-1055 moves that link onto the module too, with its target unchanged.

Added by planner-S-1055 on 2026-12-30: the second and third items of Done when were approved on TH-1737. The page's test compares the text of these cells and of the left-out line exactly, such as `S-0001 (4)` and `S-0003, S-0004.`, so the links must not change the white space, the separators, or the counts. The completed items table has no `data-testid`.
