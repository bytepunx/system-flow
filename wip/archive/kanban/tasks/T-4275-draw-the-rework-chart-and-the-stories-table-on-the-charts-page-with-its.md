---
id: T-4275
type: task
nature: feature
title: Draw the Rework chart and the stories table on the Charts page, with its explainer and its rows in the dashboard docs
status: done
parent: S-1009
owner: alex
created: 2026-12-18T00:02:17Z
updated: 2026-12-18T18:43:43Z
transitions:
  - to: ready
    at: 2026-12-18T18:07:50Z
    by: agent-S-1009
  - to: in-progress
    at: 2026-12-18T18:07:52Z
    by: agent-S-1009
  - to: done
    at: 2026-12-18T18:43:43Z
    by: agent-S-1009
stream: S-1009
tags: [dashboard]
touches: [flaiover/src/lib/viz/catalog.ts, flaiover/src/lib/viz/catalog.test.ts, flaiover/src/lib/viz/charts.ts, flaiover/src/lib/viz/charts.test.ts, flaiover/src/lib/viz/explain.ts, flaiover/src/lib/viz/explain.test.ts, "flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts", design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4273]
usage:
  source: log
  seconds: 2151
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2641
      output: 43624
      cache_read: 11433986
      cache_write: 231600
      cost: 4.5819
---
# T-4275 Draw the Rework chart and the stories table on the Charts page, with its explainer and its rows in the dashboard docs

## Work

Add the kind `rework`, titled Rework, to `FLOW_KINDS` in `flaiover/src/lib/viz/catalog.ts`, after Merge Queue. Add `reworkChart` in `charts.ts`, from `rework` in `flai stats --json`:

- per ISO week, at its Monday, bars of `sent_back` stacked by cause;
- `revalidations_per_landed` as a line, with a gap in a week with no story landed;
- on a second axis, `job_seconds` and `rework_seconds` in hours as two lines.

It takes the window alone, as Merge Queue does.

On `flaiover/src/routes/charts/[kind]/+page.svelte`, under the chart:

- a table of the window's stories with the most revalidations, from `items[].rework`, each linked to its item page;
- the table view of each week's values;
- `rework-none` when flai sends no `rework`, saying to upgrade it.

In `explain.ts`, write the chart's explainer, anchored at `metrics.md`'s `## Rework (E-0041)`. Add a row for the page to `design/system/flaiover-dashboard.md`'s Views table and to `docs/users/flaiover.md`'s Charts table.

Test the chart's series and gaps in `charts.test.ts`, the page's table and note in `charts.svelte.test.ts`, and the kind in `catalog.test.ts`.

Waits for T-4273: `explain.test.ts` reads `metrics.md`'s new heading and Charts row, and the JSON keys come from the ADR. It runs beside T-4274, since no path is shared.

## Done when

- `flai test` on the flaiover paths passes, `explain.test.ts` and svelte-check included.
- The Charts page lists Rework and draws it from a fixture report carrying `rework`.

## Notes
