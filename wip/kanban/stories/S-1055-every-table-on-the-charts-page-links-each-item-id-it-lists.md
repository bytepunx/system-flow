---
id: S-1055
type: story
nature: improvement
title: Every table on the charts page links each item ID it lists
status: backlog
parent: E-0044
owner: alex
created: 2026-12-23T05:53:29Z
updated: 2026-12-24T04:26:31Z
transitions: []
tags: [dashboard]
topics: [dashboard]
touches: ["flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts"]
after: [S-1048]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 294
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 56
          output: 10035
          cache_read: 5178668
          cache_write: 214463
          cost: 2.9524
    - kind: orchestrator
      seconds: 105
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 43
          output: 254
          cache_read: 1596973
          cache_write: 142968
          cost: 0.6562
draft: true
forecast:
  duration: 25m
  delivery: 2026-12-25T18:15:00Z
  basis: "Its own forecast of 25m; 37th in the pull order with an in-progress limit of 2, behind S-1014, S-1031, S-1058, S-0241, S-1032, S-1033, S-1034, S-1035, S-1036, S-1037, S-1038, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1039, S-1040, S-1041, S-1042, S-1043, S-1044, S-1045, S-1046, S-1047, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053 and S-1054."
  by: flai
  at: 2026-12-24T04:26:31Z
---
# S-1055 Every table on the charts page links each item ID it lists

## Goal

The charts page's tables link each item they list, and the page drops its own `itemHref` for S-1048's module. Today some of its tables link and others do not.

This is table E of E-0044's inventory, with the cost-of-delay order's left-out line the explorer found beside it.

## Acceptance criteria

- [ ] The page builds every item link through the module, and its `itemHref` is gone.
- [ ] These link each item they list: the cost-of-delay order table, the stories it leaves out, the most-revalidated stories per week in the rework table, the usage and cost tables, the timer table, and the completed items table.
- [ ] The tables that link today still link to the same pages.
- [ ] The page's test finds a link in each of those tables.

## Tasks
- T-4479 The charts page builds its item links through the module and links the items in every table

## Notes

The epic's proposed story 5, second half. The chart canvases in `Chart.svelte` and the epic picker's `<option>` elements cannot hold a link and stay text, as the epic's Notes say.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `routes/charts/[kind]/+page.svelte` | Declared. Every criterion: table E's rows, the page's `itemHref`, and the explorer's find of the left-out line. |
| `routes/charts/[kind]/charts.svelte.test.ts` | Declared. Criterion 4. The explorer confirmed the test's path. |

Not taken from co-change: `lib/viz/charts.ts` and its test (61%), which build the charts' series and not the tables' links; `design/system/flaiover-dashboard.md` (37%) and `docs/users/flaiover.md` (34%), since S-1048 describes the rule. `SpendTable.svelte` (10%) lists buckets, not item IDs, and `WaitTable.svelte` links its items already. No folder touch.

Revisited by planner-S-1055 on 2026-12-23 against the page on main (987 lines):

- The tables of criterion 2 are where table E puts them: `cod-order-table` (`p.id`), the `cod-left-out` line (`ordered.left_out.join`), `rework-table`'s most revalidated column (`w.repeated`), `usage-table` and its `usage-strategic` row (`i.id`), `timer-table` (`i.id`), and the completed items table (`i.id`).
- Two links exist today: `rework-stories` through `itemHref`, and `drift-table`, which calls `resolve('/items/[id]', …)` itself. Criterion 1 moves both onto the module; criterion 3 keeps their targets.
- `lib/idlinks.ts` and `IdLink.svelte` are not on main yet.

Tasks and layers: one task, T-4479, since both touches change together.

`after`: S-1048. This story reads its `lib/idlinks.ts` and `IdLink.svelte`.

Figures:

- Forecast 25m, raised from `flai forecast`'s 5m (49 s per unit over size 6, small band). The page is large and the change spans seven tables, the left-out line, and the drift table's own link, each with an assertion to add. Delivery is `flai forecast`'s, 2026-12-26T01:39Z, from the story's place in the pull order (37th, in-progress limit 2).
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where the orchestrator's recommendation of `time_lost_per_cycle: 1h` on E-0044 awaits the operator. The value is written once it is set.
