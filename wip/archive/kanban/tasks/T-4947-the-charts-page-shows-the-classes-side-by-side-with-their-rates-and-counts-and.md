---
id: T-4947
type: task
nature: feature
title: The charts page shows the classes side by side with their rates and counts, and says that a decision nobody looked at counts as not overruled
status: done
parent: S-1143
owner: alex
created: 2027-01-01T02:53:29Z
updated: 2027-01-02T06:47:00Z
transitions:
  - to: ready
    at: 2027-01-02T06:36:06Z
    by: agent-S-1143
  - to: in-progress
    at: 2027-01-02T06:36:06Z
    by: agent-S-1143
  - to: done
    at: 2027-01-02T06:47:00Z
    by: agent-S-1143
stream: S-1143
tags: [dashboard]
touches: [flaiover/src/lib/strategic.ts, flaiover/src/lib/strategic.test.ts, flaiover/src/lib/viz/catalog.ts, flaiover/src/lib/viz/catalog.test.ts, flaiover/src/lib/viz/charts.ts, flaiover/src/lib/viz/charts.test.ts, flaiover/src/lib/viz/explain.ts, flaiover/src/lib/viz/explain.test.ts, "flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts", design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4945]
usage:
  source: log
  seconds: 654
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 657
      output: 33157
      cache_read: 3600404
      cache_write: 286739
      cost: 3.355
---
# T-4947 The charts page shows the classes side by side with their rates and counts, and says that a decision nobody looked at counts as not overruled

## Work

Add the chart `Overrule Rate` to the charts page, at `/charts/overrule-rate`, in the strategic group after Strategic Use. It waits for T-4945, whose definition of `overrules` and Charts row it draws from. It does not wait for the code that computes the section: it computes nothing itself, and its tests give it reports of that shape.

**The chart.** One bar for each of the nine classes, side by side, in the order flai sends them. A bar's height is the rate in percent. Under each class stand its counts, such as `3 of 21`, so that no rate is ever shown alone. A dashed line marks the total's rate, and its label has the total's counts.

| Class | What it shows |
|-------|---------------|
| With decisions, some overruled | A bar and its counts |
| With decisions, none overruled | No height, and `0 of 12` |
| With no decisions | No bar, and `no decisions` |

**Under the chart**, always there and not behind a tooltip:

- a sentence that a decision nobody looked at counts as not overruled, so a low rate does not prove that the decisions were right;
- a sentence that a decision in two classes counts in both;
- a link to the delegate's page, where the operator turns a class off.

**The table view** lists each class with its decisions, those overruled, and the rate, `-` where there is none, and the total last.

**When there is nothing to draw.** With no `overrules` in the report, the page says that the flai on the host sends none, with the upgrade notice the other charts use. With no decision in the window it says so in words, and shows no empty chart.

**Where it goes in the code.** Put the type of the section and the function that turns it into rows in `flaiover/src/lib/strategic.ts`, which holds the rest of what the pages read of strategic agents. The builder goes in `viz/charts.ts` beside `concurrencyChart`, which also draws one bar per category. Do not add the kind to `STRATEGIC_KINDS`: the page takes each kind there as one drawn by the day, with a type to choose. Only the window is chosen here.

Write the explainer, and a row for the chart in the dashboard's design and in the dashboard's guide, where the other strategic charts are described.

## Done when

- Tests of the rows and of the builder cover each line of the table above, the order, the total's line, and a class name flai may add later.
- Tests of the page find the chart, its table, the two sentences, and the link. They find the counts beside each rate, in the chart and in the table.
- Tests cover a report with no `overrules`, one with no decision in the window, and one decision in one class.
- Tests find the chart in the rail's strategic group and under its title, with the window as its only control. The tests of Strategic Cost and Strategic Use pass unchanged in what they expect of the page.
- `explain.test.ts` passes, with the chart's row in the metrics document.
- The chart reads in the light and in the dark theme, by the palette's tokens.
- The design and the guide say what the chart shows and how to read it.
- `flai test` passes on the paths.

## Notes
