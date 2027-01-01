---
id: S-1143
type: story
nature: feature
title: flai stats reports how often the operator overrules the delegate in each class, and the dashboard shows it
status: ready
parent: E-0046
owner: alex
created: 2027-01-01T01:45:01Z
updated: 2027-01-01T03:20:53Z
transitions:
  - to: ready
    at: 2027-01-01T03:02:19Z
    by: alex
tags: [cli, dashboard]
topics: [metrics, orchestration]
touches: [design/system/metrics.md, design/adrs/README.md, flai/internal/metrics/overrules.go, flai/internal/metrics/metrics.go, flai/cmd/stats.go, flaiover/src/lib/strategic.ts, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flai/internal/metrics/overrules_test.go, flai/internal/metrics/testdata/good.stats.golden.json, flai/internal/metrics/testdata/windows.golden.json, flai/internal/statsread/testdata/good-report.json, flaiover/src/lib/strategic.test.ts, flaiover/src/lib/viz/catalog.ts, flaiover/src/lib/viz/catalog.test.ts, flaiover/src/lib/viz/charts.ts, flaiover/src/lib/viz/charts.test.ts, flaiover/src/lib/viz/explain.ts, flaiover/src/lib/viz/explain.test.ts, "flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts", flai/cmd/stats_test.go, docs/users/flai-reference.md, docs/users/flai.md, docs/operators/index.md]
after: [S-1140]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 247
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 34
          output: 26660
          cache_read: 4934789
          cache_write: 390369
          cost: 4.6432
    - kind: orchestrator
      seconds: 152
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 42
          output: 320
          cache_read: 1752534
          cache_write: 312933
          cost: 2.6403
cost_of_delay:
  value: 62.69
  by: planner-S-1143
  at: 2027-01-01T02:54:01Z
forecast:
  duration: 1h4m
  delivery: 2027-01-01T17:12:00Z
  basis: "Its own forecast of 1h4m; 10th in the pull order with an in-progress limit of 2, behind S-1134, S-1014, S-1135, S-1137, S-1136, S-1138, S-1139, S-1140, S-1141 and S-1142."
  by: flai
  at: 2027-01-01T03:20:53Z
finalized:
  by: orchestrator
  at: 2027-01-01T02:55:51Z
---
# S-1143 flai stats reports how often the operator overrules the delegate in each class, and the dashboard shows it

## Goal

Show the operator where the delegate decides as they would and where it does not, so that they can judge which classes to leave on.

Before the delegate, they departed from a recommendation in about 12% of decisions.

## Acceptance criteria

- [ ] An ADR defines the overrule rate as the ADR's section 12 does, and `design/system/metrics.md` holds the definition
- [ ] `flai stats` reports for each class the decisions, those overruled, and the rate, by the date of the decision, within the window of the report
- [ ] A class with no decisions has no rate, and the count of decisions always stands beside a rate
- [ ] The metrics page shows the classes side by side, and says that a decision nobody looked at counts as not overruled
- [ ] Tests cover a decision overruled in a later window, one overruled twice, and a project with no delegate

## Tasks
- T-4945 An ADR and the metrics document define the overrule rate for each class of decision, with what counts, when, and what the report gives
- T-4946 flai's metrics count, for each class, the decisions the delegate made in the window and those the operator overruled
- T-4947 The charts page shows the classes side by side with their rates and counts, and says that a decision nobody looked at counts as not overruled
- T-4948 flai stats prints the overrule rate of each class with its counts, and the design and the guides say how to read it before turning a class off

## Notes

ADR-0433, section 12, settles how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

Planned on 2027-01-01 by planner-S-1143.

- **After.** ADR-0433 is on main. This story waits for S-1140 alone, and reads from it the overrule's entry and the one reading that lists a thread's decisions, each with the overrule that reversed it (T-4921). S-1135, which writes the list of the nine classes, and S-1136, which writes the decision, come before S-1140 and need no entry. It does not wait for S-1141: the chart needs nothing from the ledger's page.
- **"The metrics page"** in the fourth criterion is the dashboard's charts page, which draws everything `metrics.md` defines.
- **"Overruled twice"** in the last criterion cannot come from flai: S-1140 refuses a second overrule of one decision (TH-1840, choice 2). The tests cover both readings that remain: two overrules of one decision written by hand, which count once, and two decisions on one thread, each overruled, which count as two.
- **Touches, all files and no folder.**
  - Declared: the 10, kept. `strategic.ts` holds the section's type and rows, and the chart's builder goes in `viz/charts.ts`.
  - Layout, found from S-1009 and S-0434, which each added a section and a chart: the tests of `overrules.go` and `stats.go`; the three golden files, since the section is in every report; and the catalogue, the builders, the explainers, and the charts page, each with its test.
  - Co-change, from `flai touches suggest` on the 10 declared: `docs/users/flai.md` (40%), `docs/operators/index.md` (16%), which says how to turn a class off, and `docs/users/flai-reference.md` (12%), generated from the command's help.
  - Left out of it: `design/system/workflow.md`, since no state or move changes; `docs/operators/settings.md` and `project-manifest.md`, since no setting or flag is added; and `template/CHANGELOG.md`, since the template does not change.
  - Left out too: `flai/internal/statsread/statsread.go`, which reads every thread already, and the ADR's own file, which `flai adr new` names and `flai task done` adds.
- **Forecast, 1h04m.** As `flai forecast` gives it for 5 criteria and 27 touches. It was 30m for the 10 touches declared. It stands: S-0434, the closest, wrote an ADR, a section, and a chart from the threads in 1h04m. S-0404, S-0337, and S-1009, which read more sources, took 1h14m, 1h27m, and 2h02m.
- **Delivery, 2027-01-03T13:09Z.** As `flai forecast` gives it, 38th in the pull order. flai plays it out again after each acceptance.
- **Cost of delay, 62.69 USD a week.** As `flai cod` works it out: this story's 1h04m of the 20h25m its epic's ten open stories are forecast at, times the epic's 1,200. The input, 8h lost each week, is the operator's, on E-0046. It was 30.23 before the touches were planned.
- **What can go wrong.** An operator who replies on a thread in place of overruling is not counted, so the rate reads low. And on the day this lands the delegate may have decided little, so most classes show no rate yet.
