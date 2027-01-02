---
id: S-1178
type: story
nature: improvement
title: A chart that cannot read the conflict log or git sends the operator to flai stats for the reason
status: backlog
owner: alex
created: 2027-01-02T08:59:39Z
updated: 2027-01-02T12:58:34Z
transitions: []
tags: [cli, dashboard]
topics: [metrics, dashboard]
touches: [flai/internal/statsread/statsread.go, flai/internal/statsread/statsread_test.go, flai/internal/statsread/testdata/good-report.json, flai/internal/metrics/metrics.go, flai/internal/metrics/testdata/good.stats.golden.json, flai/internal/storygit/committed.go, flai/internal/hostapi/reads_test.go, flai/cmd/stats.go, flai/cmd/stats_test.go, flaiover/src/lib/viz/charts.ts, flaiover/src/lib/viz/charts.test.ts, "flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts", design/system/metrics.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/adrs/README.md, docs/users/flai.md, docs/users/flai-reference.md, docs/users/flaiover.md, docs/operators/index.md, design/issues/I-0553-a-chart-that-cannot-read-the-conflict-log-or-git-sends-the-operator-to-flai.md, design/issues/summary.md]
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
      seconds: 228
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 36
          output: 24680
          cache_read: 4170469
          cache_write: 291347
          cost: 3.6586
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: flai
    at: 2027-01-02T08:59:39Z
  value: 12.5
  by: planner-S-1178
  at: 2027-01-02T12:57:42Z
forecast:
  duration: 54m
  delivery: 2027-01-04T18:43:00Z
  basis: "Its own forecast of 54m; 51st in the pull order with an in-progress limit of 2, behind S-0998, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157, S-1158, S-1161, S-1162, S-1163, S-1164, S-1165, S-1168, S-1169, S-1170, S-1171, S-1172, S-1173, S-1174, S-1175, S-1176 and S-1177."
  by: flai
  at: 2027-01-02T12:58:16Z
finalized:
  by: orchestrator
  at: 2027-01-02T12:58:34Z
---
# S-1178 A chart that cannot read the conflict log or git sends the operator to flai stats for the reason

## Goal

This story remediates [I-0553](../../../design/issues/I-0553-a-chart-that-cannot-read-the-conflict-log-or-git-sends-the-operator-to-flai.md), "A chart that cannot read the conflict log or git sends the operator to flai stats for the reason". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0553 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0553 is closed with `flai issue close I-0553 --reason` saying what fixed it

## Tasks
- T-5085 flai's stats report names each source it could not read, with the reason, with an ADR
- T-5086 A chart whose source flai could not read shows flai's reason on the page
- T-5087 The operators guide no longer lists flai stats as a shell step, and I-0553 is closed

## Notes

Cost of delay inputs set by flai from I-0553. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1.1 cycles of 168h (first reported 2026-12-25T08:17:25Z, 8 days before this story).

### Planning

Planned on 2027-01-02 by planner-S-1178, from a reading of the code of the main checkout. No test was run.

- **What goes wrong.** When flai cannot read the conflict log or git, it writes the error to its own log and leaves the figures out of the report. The report never says why, so the charts page can only send the operator to `flai stats`, where the error is on the screen.
- **The solution.** The report gets a list, `unread`, with an entry for each source flai could not read and the reason in flai's words. The chart's notice shows that reason.
- **Why the report and not a new method.** The dashboard already asks for the report, and `flai stats --json` then says the same. An older dashboard passes over the key.
- **Four sources.** The issue names two. The report names the merge queue's log and the digest too, since the same code drops their reasons, and the Digest chart's notice also names `flai stats`.
- **An ADR.** `metrics.md` is the contract between flai and the dashboard, which only an ADR changes.
- **Left as it is.** A damaged line in a log is still corrected by hand on the host. T-5087 records that as an issue of its own, with a row in the operators guide's shell list.
- **Layers.** T-5085, then T-5086, which shows what it adds to the report, then T-5087, which describes both.
- **`after`.** None: the story reads no other open story's output.
- **Touches.** The story declared none. All are files.
  - Goal and criteria: the charts page, which the issue names, with its test; the issue and its summary.
  - Layout: `statsread.go` reads the sources, `metrics.go` holds the report, and `committed.go` words the errors on git, with their tests and the two golden reports. `reads_test.go` tests what the host API answers. `stats.go` holds the command's help. `charts.ts` holds the report's type on the dashboard, with its test.
  - Design: `metrics.md`, `flai-cli.md`, and `flaiover-dashboard.md` describe the report and the notices. `design/adrs/README.md` is the index the new ADR goes into. Its own file has no name yet.
  - Co-change: `flai.md`, `flai-reference.md`, `flaiover.md`, and the operators guide.
  - Left out of what co-change lists: `settings.md`, `project-manifest.md`, `workflow.md`, `strategic-agents.md`, `agent-adapters.md`, `dashboard-host-channel.md`, and the template's files, since no setting, role, or method changes.
- **Forecast 54m**, as `flai forecast` gives it from 2 criteria and 23 touches. The two nearest done stories took 30m and 61m of agent time: S-1143, which added a key to the report and a chart, and S-1044, which changed notices of the charts page. Twenty-one done stories of 10 to 26 touches that changed both flai and the dashboard have a median of 69m, but most are larger than this one.
- **Cost of delay 12.50 USD a week**, as `flai cod` gives it: 5 minutes lost each weekly cycle at 150 USD an hour. Unadjusted, since the issue has one occurrence, found in an inventory and not met in use.
