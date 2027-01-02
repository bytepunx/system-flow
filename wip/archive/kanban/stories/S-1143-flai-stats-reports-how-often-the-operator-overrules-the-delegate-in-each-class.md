---
id: S-1143
type: story
nature: feature
title: flai stats reports how often the operator overrules the delegate in each class, and the dashboard shows it
status: done
parent: E-0046
owner: alex
created: 2027-01-01T01:45:01Z
updated: 2027-01-02T07:12:55Z
transitions:
  - to: ready
    at: 2027-01-01T03:02:19Z
    by: alex
  - to: in-progress
    at: 2027-01-02T06:33:06Z
    by: agent-S-1143
  - to: review
    at: 2027-01-02T07:03:21Z
    by: agent-S-1143
  - to: validate
    at: 2027-01-02T07:05:14Z
    by: flai
  - to: done
    at: 2027-01-02T07:12:55Z
    by: alex
tags: [cli, dashboard]
topics: [metrics, orchestration]
touches: [design/system/metrics.md, design/adrs/README.md, flai/internal/metrics/overrules.go, flai/internal/metrics/metrics.go, flai/cmd/stats.go, flaiover/src/lib/strategic.ts, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flai/internal/metrics/overrules_test.go, flai/internal/metrics/testdata/good.stats.golden.json, flai/internal/metrics/testdata/windows.golden.json, flai/internal/statsread/testdata/good-report.json, flaiover/src/lib/strategic.test.ts, flaiover/src/lib/viz/catalog.ts, flaiover/src/lib/viz/catalog.test.ts, flaiover/src/lib/viz/charts.ts, flaiover/src/lib/viz/charts.test.ts, flaiover/src/lib/viz/explain.ts, flaiover/src/lib/viz/explain.test.ts, "flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts", flai/cmd/stats_test.go, docs/users/flai-reference.md, docs/users/flai.md, docs/operators/index.md, design/adrs/0438-flai-stats-reports-for-each-class-of-decision-the-decisions-the-delegate-made.md]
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
  source: log
  seconds: 1821
  priced_by: harness
  turns:
    - day: 2027-01-02
      test_runs: 1
      work: 38
  subagents:
    - type: general-purpose
      runs: 2
      calls: 28
      cost: 3.628
      last: 2027-01-02T06:36:33Z
    - type: verifier
      runs: 2
      calls: 16
      cost: 0.7428
      last: 2027-01-02T06:58:45Z
  models:
    - model: claude-opus-5-6
      input: 1883
      output: 95054
      cache_read: 10321723
      cache_write: 822030
      cost: 9.6182
    - model: claude-sonnet-5-6
      input: 36
      output: 13418
      cache_read: 1200516
      cache_write: 195388
      cost: 0.7428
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
      seconds: 747
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 70
          output: 541
          cache_read: 2905959
          cache_write: 429253
          cost: 4.2652
        - model: claude-sonnet-5-6
          input: 8
          output: 23
          cache_read: 482702
          cache_write: 41944
          cost: 0.2539
cost_of_delay:
  value: 62.69
  by: planner-S-1143
  at: 2027-01-01T02:54:01Z
forecast:
  duration: 1h4m
  delivery: 2027-01-02T07:51:00Z
  basis: "Its own forecast of 1h4m; 2nd in the pull order with an in-progress limit of 2, behind S-1141."
  by: flai
  at: 2027-01-02T06:32:38Z
finalized:
  by: orchestrator
  at: 2027-01-01T02:55:51Z
evidence:
  - criterion: "An ADR defines the overrule rate as the ADR's section 12 does, and `design/system/metrics.md` holds the definition"
    commit: fc8e942997f2f0d1583d0cd355d472f1bea68d1f
    files: [design/adrs/0438-flai-stats-reports-for-each-class-of-decision-the-decisions-the-delegate-made.md, design/adrs/README.md, design/system/metrics.md]
    test: "flai check --strict and the markdown lint in the close-out; the verifier compared both with ADR-0433 section 12"
    by: agent-S-1143
    at: 2027-01-02T07:03:17Z
  - criterion: "`flai stats` reports for each class the decisions, those overruled, and the rate, by the date of the decision, within the window of the report"
    commit: fc8e942997f2f0d1583d0cd355d472f1bea68d1f
    files: [flai/internal/metrics/overrules.go, flai/internal/metrics/metrics.go, flai/cmd/stats.go]
    test: TestStatsReportsTheOverruleRate, TestOverrulesCountEachClassOfDecision, and TestOverrulesCountTheWindowsEdges
    by: agent-S-1143
    at: 2027-01-02T07:03:17Z
  - criterion: A class with no decisions has no rate, and the count of decisions always stands beside a rate
    commit: fc8e942997f2f0d1583d0cd355d472f1bea68d1f
    files: [flai/internal/metrics/overrules.go, flai/cmd/stats.go, flaiover/src/lib/strategic.ts, flaiover/src/lib/viz/charts.ts, "flaiover/src/routes/charts/[kind]/+page.svelte"]
    test: TestPrintOverrulesRoundsTheRate, TestComputeReportsNoRateWithoutADelegate, and the overrule rate tests of strategic.test.ts and charts.test.ts
    by: agent-S-1143
    at: 2027-01-02T07:03:17Z
  - criterion: The metrics page shows the classes side by side, and says that a decision nobody looked at counts as not overruled
    commit: fc8e942997f2f0d1583d0cd355d472f1bea68d1f
    files: [flaiover/src/lib/viz/charts.ts, flaiover/src/lib/viz/catalog.ts, "flaiover/src/routes/charts/[kind]/+page.svelte"]
    test: the overrule rate tests of charts.test.ts and charts.svelte.test.ts
    by: agent-S-1143
    at: 2027-01-02T07:03:17Z
  - criterion: Tests cover a decision overruled in a later window, one overruled twice, and a project with no delegate
    commit: fc8e942997f2f0d1583d0cd355d472f1bea68d1f
    files: [flai/internal/metrics/overrules_test.go, flai/cmd/stats_test.go]
    test: TestAnOverruleCountsInTheWindowOfItsDecision, TestOverrulesOfOneThread, and TestComputeReportsNoRateWithoutADelegate
    by: agent-S-1143
    at: 2027-01-02T07:03:17Z
---
# S-1143 flai stats reports how often the operator overrules the delegate in each class, and the dashboard shows it

## Goal

Show the operator where the delegate decides as they would and where it does not, so that they can judge which classes to leave on.

Before the delegate, they departed from a recommendation in about 12% of decisions.

## Acceptance criteria

- [x] An ADR defines the overrule rate as the ADR's section 12 does, and `design/system/metrics.md` holds the definition
- [x] `flai stats` reports for each class the decisions, those overruled, and the rate, by the date of the decision, within the window of the report
- [x] A class with no decisions has no rate, and the count of decisions always stands beside a rate
- [x] The metrics page shows the classes side by side, and says that a decision nobody looked at counts as not overruled
- [x] Tests cover a decision overruled in a later window, one overruled twice, and a project with no delegate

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
- 2027-01-02T07:05:14Z: moved to validate: approved by alex at 2027-01-02T07:04:03Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
