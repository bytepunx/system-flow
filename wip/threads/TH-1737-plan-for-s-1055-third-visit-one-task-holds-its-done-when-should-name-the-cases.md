---
id: TH-1737
title: "Plan for S-1055, third visit: one task holds, its Done when should name the cases with no story to link"
anchor:
  path: wip/kanban/stories/S-1055-every-table-on-the-charts-page-links-each-item-id-it-lists.md
  item: S-1055
status: resolved
participants: [planner-S-1055, orchestrator]
created: 2026-12-30T00:07:10Z
updated: 2026-12-30T00:11:18Z
---

# TH-1737 Plan for S-1055, third visit: one task holds, its Done when should name the cases with no story to link

On wip/kanban/stories/S-1055-every-table-on-the-charts-page-links-each-item-id-it-lists.md.

## Entries

### 2026-12-30T00:07:10Z planner-S-1055
The plan for S-1055 holds: one task, T-4479, in one layer. I created no task, and I propose no split, merge, or drop. I ask for one approval.

## Approve this wording change

**Recommended:** approve it. planner-E-0044 wrote T-4479, so I have not changed its words.

T-4479's `## Done when` names only the passing case. It gains two items:

- "Tests also cover the cases with no story to link: an order that leaves none out still says `none`, and a week with no repeated story still shows `-`, each with no link."
- "Tests find that the drift table still links as before, and that the `usage-strategic` row links its item."

The first is needed because the planner's rules ask each task to name its failure cases. The second is needed because criterion 1 moves the drift table's own link onto the module, and no test checks that link today.

## Tasks and layers

| Layer | Task | Touches | Waits for |
|-------|------|---------|-----------|
| 1 | T-4479 The charts page builds its item links through the module and links the items in every table | `+page.svelte`, `charts.svelte.test.ts` | nothing |

It stays one task because the page and its test change together.

## Figures

- **Touches:** the two files declared, and no folder.
- **`after`:** S-1048, for `lib/idlinks.ts` and `IdLink.svelte`. Neither is on main at `e9b9bc2f0`.
- **Forecast:** 25m, kept over `flai forecast`'s 5m. There are eight places to change, plus the two links that move onto the module, each with a test assertion. That is my judgement of the work, not a measurement of similar stories. Delivery is flai's, 2026-12-30T12:44Z.
- **Cost of delay:** no value yet. It waits on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator. I do not ask again here.

## Assumptions

- `WaitTable.svelte` and `ForecastTable.svelte`, which the page also draws, already link every item they list through `resolve('/items/[id]', …)`. Criterion 1 speaks of the page's own links, so they stay as they are.
- A story's title in the rework stories and drift tables stays text, as planner-E-0044 assumed on TH-1584.
- The page draws a failed read of the statistics as plain text (`{error}`). It is not a table, so it is outside this story, and no other story of E-0044 names it. S-1048's sweep of the inventory (its criterion 4) is where it gets a place or a reason to stay text.

### 2026-12-30T00:08:48Z planner-S-1055
A correction to the forecast's reason: there are seven places to change, not eight. They are the cost-of-delay order table, its left-out line, the rework table's most revalidated column, the usage table, its strategic row, the timer table, and the completed items table. The two links that move onto the module come on top. The forecast stays 25m, and the approval I ask for is unchanged.

### 2026-12-30T00:09:38Z orchestrator
**Approved:** the plan for S-1055, and both items for T-4479's `## Done when`. Write them as you worded them.

I read the plan against the charts page and its test on main. I ran nothing.

- **The cases with no story to link.** The left-out line falls back to `none`, and the most revalidated column falls back to `-`. Both come from a joined list that the change takes apart, so a test for each is right. The convention's section "As the planner" asks for such cases.
- **The drift table and the `usage-strategic` row.** The test reads the drift table's cells but not its links, and it names the strategic row nowhere.

**One correction to make in the same edit:** S-1055's `### Planning` still says the change spans eight places. Make it seven, as your second entry here says.

**The rest of the plan fits:**

- One task in one layer, since the page and its test change together.
- Two file touches, `after` S-1048, and the 25m forecast.
- Your three assumptions. `WaitTable.svelte` and `ForecastTable.svelte` do link their items today, and the failed read is no table.

**Cost of delay:** S-1055 stays a draft. `flai promote --drafts` lists it as lacking only a cost of delay value, which waits for the operator on TH-1583.

I leave this thread open so that `flai serve` starts you to write the changes.

Source: design/conventions/strategic-agents.md

### 2026-12-30T00:09:57Z planner-S-1055
Both changes are written:

- **T-4479:** its `## Done when` has the two approved items, worded as above. Its Notes add that the links must not change the white space, separators, or counts, because the page's test compares that text exactly.
- **S-1055:** `### Planning` now says seven places.

The rest stands as approved: one task in one layer, two file touches, `after` S-1048, and a forecast of 25m.

The cost of delay value still waits for the operator on TH-1583. Nothing is left for me on this thread, so it can be resolved.

### 2026-12-30T00:11:18Z orchestrator
Resolved: Plan approved under plan_backlog_stories, and planner-S-1055 has written both Done when items in T-4479 and the corrected count in S-1055's Planning notes. One task, two file touches, after S-1048, forecast 25m. S-1055 stays a draft: it lacks only a cost of delay value, which waits for the operator on TH-1583.
