---
id: S-1055
type: story
nature: improvement
title: Every table on the charts page links each item ID it lists
status: done
parent: E-0044
owner: alex
created: 2026-12-23T05:53:29Z
updated: 2026-12-30T10:29:11Z
transitions:
  - to: ready
    at: 2026-12-30T06:09:15Z
    by: alex
  - to: in-progress
    at: 2026-12-30T10:04:40Z
    by: agent-S-1055
  - to: review
    at: 2026-12-30T10:20:47Z
    by: agent-S-1055
  - to: validate
    at: 2026-12-30T10:28:11Z
    by: flai
  - to: done
    at: 2026-12-30T10:29:11Z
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
  source: log
  seconds: 977
  priced_by: harness
  turns:
    - day: 2026-12-30
      ceremony: 1
      work: 40
  subagents:
    - type: verifier
      runs: 1
      calls: 10
      cost: 0.28
      last: 2026-12-30T10:10:58Z
  models:
    - model: claude-opus-5-5
      input: 88
      output: 15558
      cache_read: 4834651
      cache_write: 127075
      cost: 2.295
    - model: claude-sonnet-5-6
      input: 22
      output: 5563
      cache_read: 544220
      cache_write: 67964
      cost: 0.28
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
  delivery: 2026-12-30T10:44:00Z
  basis: "Its own forecast of 25m; 2nd in the pull order with an in-progress limit of 4, behind S-1052, S-1053 and S-0241."
  by: flai
  at: 2026-12-30T10:04:35Z
finalized:
  by: alex
  at: 2026-12-30T06:07:56Z
evidence:
  - criterion: "The page builds every item link through the module, and its `itemHref` is gone."
    commit: 0eb0c0be2b4e93bd5e0479e419afd387fe5b1b12
    files: ["flaiover/src/routes/charts/[kind]/+page.svelte"]
    test: "itemHref removed; every item link is IdLink; verifier review; close-out passed at 0eb0c0be2"
    by: agent-S-1055
    at: 2026-12-30T10:20:42Z
  - criterion: "These link each item they list: the cost-of-delay order table, the stories it leaves out, the most-revalidated stories per week in the rework table, the usage and cost tables, the timer table, and the completed items table."
    commit: 0eb0c0be2b4e93bd5e0479e419afd387fe5b1b12
    files: ["flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts"]
    test: charts.svelte.test.ts idLinks assertions on cod-order-table, cod-left-out, rework-table, usage-table, usage-strategic, timer-table, completed-table
    by: agent-S-1055
    at: 2026-12-30T10:20:42Z
  - criterion: The tables that link today still link to the same pages.
    commit: 0eb0c0be2b4e93bd5e0479e419afd387fe5b1b12
    files: ["flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts"]
    test: "rework-stories and drift-table still link /items/<id> (charts.svelte.test.ts rework and touches drift tests)"
    by: agent-S-1055
    at: 2026-12-30T10:20:42Z
  - criterion: The page's test finds a link in each of those tables.
    commit: 0eb0c0be2b4e93bd5e0479e419afd387fe5b1b12
    files: ["flaiover/src/routes/charts/[kind]/charts.svelte.test.ts"]
    test: flaiover vitest tier passed in the close-out, with the none and - cases linking nothing
    by: agent-S-1055
    at: 2026-12-30T10:20:42Z
---
# S-1055 Every table on the charts page links each item ID it lists

## Goal

The charts page's tables link each item they list, and the page drops its own `itemHref` for S-1048's module. Today some of its tables link and others do not.

This is table E of E-0044's inventory, with the cost-of-delay order's left-out line the explorer found beside it.

## Acceptance criteria

- [x] The page builds every item link through the module, and its `itemHref` is gone.
- [x] These link each item they list: the cost-of-delay order table, the stories it leaves out, the most-revalidated stories per week in the rework table, the usage and cost tables, the timer table, and the completed items table.
- [x] The tables that link today still link to the same pages.
- [x] The page's test finds a link in each of those tables.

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
- 2026-12-30T10:28:11Z: moved to validate: approved by alex at 2026-12-30T10:27:05Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
