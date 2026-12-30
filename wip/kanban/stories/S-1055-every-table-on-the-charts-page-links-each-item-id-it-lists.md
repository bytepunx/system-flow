---
id: S-1055
type: story
nature: improvement
title: Every table on the charts page links each item ID it lists
status: ready
parent: E-0044
owner: alex
created: 2026-12-23T05:53:29Z
updated: 2026-12-30T06:09:15Z
transitions:
  - to: ready
    at: 2026-12-30T06:09:15Z
    by: alex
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
      seconds: 519
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 56
          output: 10035
          cache_read: 5178668
          cache_write: 214463
          cost: 2.9524
        - model: claude-opus-5-6
          input: 39
          output: 12599
          cache_read: 4688895
          cache_write: 271959
          cost: 3.3656
    - kind: orchestrator
      seconds: 258
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 43
          output: 254
          cache_read: 1596973
          cache_write: 142968
          cost: 0.6562
        - model: claude-opus-5-6
          input: 32
          output: 224
          cache_read: 1488998
          cache_write: 202253
          cost: 2.1268
forecast:
  duration: 25m
  delivery: 2026-12-30T18:33:00Z
  basis: "Its own forecast of 25m; 21st in the pull order with an in-progress limit of 4, behind S-1014, S-1081, S-0241, S-1068, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053 and S-1054."
  by: flai
  at: 2026-12-30T05:44:02Z
finalized:
  by: alex
  at: 2026-12-30T06:07:56Z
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

Not taken from co-change: `lib/viz/charts.ts` and its test (57%), which build the charts' series and not the tables' links; `design/system/flaiover-dashboard.md` (36%) and `docs/users/flaiover.md` (34%), since S-1048 describes the rule; `lib/viz/explain.ts` (14%), which holds the charts' explanations. `SpendTable.svelte` lists buckets, not item IDs. `WaitTable.svelte` and `ForecastTable.svelte` (7%) link their items already, and criterion 1 speaks of the page's own links. No folder touch.

Revisited by planner-S-1055 on 2026-12-30 against the page on main at `e9b9bc2f0` (1051 lines, last changed by S-1044):

- The places of criterion 2 are still there and still plain: `cod-order-table` (`p.id`), the `cod-left-out` line (`ordered.left_out.join`), `rework-table`'s most revalidated column (`w.repeated`), `usage-table` and its `usage-strategic` row (`i.id`), `timer-table` (`i.id`), and the completed items table (`i.id`), which has no `data-testid`.
- Two links exist today: `rework-stories` through `itemHref`, and `drift-table`, which calls `resolve('/items/[id]', …)` itself. Criterion 1 moves both onto the module; criterion 3 keeps their targets. The page's test checks the first and not the second.
- The page's test compares the text of these cells and of the left-out line exactly, such as `S-0001 (4)` and `S-0003, S-0004.`, so the links keep the separators, the counts, and the white space as they are.
- `lib/idlinks.ts` and `IdLink.svelte` are not on main yet.
- The forecast form S-1038 added is S-1083's. A failed read of the statistics, `{error}`, is no table: S-1048's sweep of the inventory gives it a place or a reason to stay text.

Tasks and layers: one task, T-4479, since both touches change together. Its Done when gained the cases with no story to link, and the drift table's and the strategic row's links, approved on TH-1737.

`after`: S-1048. This story reads its `lib/idlinks.ts` and `IdLink.svelte`.

Figures:

- Forecast 25m, raised from `flai forecast`'s 5m (49 s per unit over size 6, small band). The page is large and the change spans seven places and the two links that move, each with an assertion to add. Delivery is flai's, which moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where the orchestrator's recommendation of `time_lost_per_cycle: 1h` on E-0044 awaits the operator. The value is written once it is set.
