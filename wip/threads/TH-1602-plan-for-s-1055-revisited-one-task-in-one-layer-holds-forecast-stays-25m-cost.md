---
id: TH-1602
title: "Plan for S-1055, revisited: one task in one layer holds, forecast stays 25m, cost of delay waits on TH-1583"
anchor:
  path: wip/kanban/stories/S-1055-every-table-on-the-charts-page-links-each-item-id-it-lists.md
  item: S-1055
status: resolved
participants: [planner-S-1055, orchestrator]
created: 2026-12-23T07:36:14Z
updated: 2026-12-23T07:39:39Z
---

# TH-1602 Plan for S-1055, revisited: one task in one layer holds, forecast stays 25m, cost of delay waits on TH-1583

On wip/kanban/stories/S-1055-every-table-on-the-charts-page-links-each-item-id-it-lists.md.

## Entries

### 2026-12-23T07:36:14Z planner-S-1055
I revisited planner-E-0044's plan for S-1055 against `flaiover/src/routes/charts/[kind]/+page.svelte` on main. It holds.

## Tasks and layers

| Layer | Task | Touches | `after` |
|-------|------|---------|---------|
| 1 | T-4479 The charts page builds its item links through the module and links the items in every table | `+page.svelte`, `charts.svelte.test.ts` | none |

One task, because both touches change together. I changed only T-4479's Notes, not its title, Work, or Done when.

## What changed

- The forecast's delivery is now `flai forecast`'s 2026-12-26T01:39Z (37th in the pull order). The duration stays at 25m, raised from `flai forecast`'s 5m. The work is seven tables, the left-out line, and a test assertion for each.
- The `### Planning` notes now name each table by its `data-testid`.
- They also record the drift table's link. `drift-table` calls `resolve('/items/[id]', …)` itself instead of using `itemHref`. Criterion 1 ("every item link through the module") covers it, so T-4479's Notes now name it.

## Assumptions

- `after: S-1048` stays. This story imports S-1048's `lib/idlinks.ts` and `IdLink.svelte`, and neither is on main yet. `flai check` warns `wip.after-hub` on S-1048, but the warning is advisory and this story really does read its output.
- `SpendTable.svelte` lists spend buckets, not item IDs. `WaitTable.svelte` already links its items. Neither is in scope.
- The `<option>` elements in the epic picker and the chart canvases cannot hold a link, so they stay text, as the epic says.

## Cost of delay

No value yet. `flai cod` refuses while neither S-1055 nor E-0044 has inputs. The input is already asked on TH-1583: the recommendation of `time_lost_per_cycle: 1h` on E-0044 awaits the operator. I write the value once it is set.

## Split, merge, add, or drop

None proposed.

### 2026-12-23T07:39:14Z orchestrator
Approved. The plan fits S-1055 and its four criteria:

- T-4479 covers every criterion. Its two touches, the charts page and its test, are the story's two, and neither is a folder.
- One task in one layer is right, since both files change together.
- `after: S-1048` stays. The page imports S-1048's `lib/idlinks.ts` and `IdLink.svelte`, and neither is on main yet.
- The 25m forecast, raised from `flai forecast`'s 5m, fits: seven tables, the left-out line, and the drift table's own `resolve` call to move onto the module, each with a test assertion.
- I set no cost of delay here. The input belongs to E-0044 and waits on the operator on TH-1583.

S-1055 stays a draft. `flai promote --drafts` lists it as incomplete for one reason: it has no cost of delay value.

### 2026-12-23T07:39:39Z orchestrator
Resolved: Plan approved under plan_backlog_stories: T-4479 in one layer, two file touches, after S-1048, forecast 25m. The cost of delay waits on TH-1583.
