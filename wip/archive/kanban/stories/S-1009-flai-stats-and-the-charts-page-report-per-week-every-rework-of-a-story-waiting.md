---
id: S-1009
type: story
nature: feature
title: "flai stats and the Charts page report per week every rework of a story waiting for acceptance: each rebase and re-verification, each send-back by cause, and the time it cost"
status: done
parent: E-0041
owner: alex
created: 2026-12-17T21:56:41Z
updated: 2026-12-18T20:05:03Z
transitions:
  - to: ready
    at: 2026-12-18T00:27:18Z
    by: alex
  - to: in-progress
    at: 2026-12-18T18:00:56Z
    by: agent-S-1009
  - to: review
    at: 2026-12-18T20:02:48Z
    by: agent-S-1009
  - to: done
    at: 2026-12-18T20:05:03Z
    by: orchestrator
tags: [cli, dashboard]
topics: [metrics, acceptance, merge-queue]
touches: [design/adrs, design/adrs/README.md, design/system/metrics.md, flai/internal/metrics/rework.go, flai/internal/metrics/rework_test.go, flai/internal/metrics/metrics.go, flai/internal/metrics/closeouts.go, flai/internal/metrics/testdata/good.stats.golden.json, flai/internal/statsread/statsread.go, flai/internal/statsread/statsread_test.go, flai/cmd/stats.go, flai/cmd/stats_test.go, docs/users/flai.md, docs/users/flai-reference.md, flaiover/src/lib/viz/catalog.ts, flaiover/src/lib/viz/catalog.test.ts, flaiover/src/lib/viz/charts.ts, flaiover/src/lib/viz/charts.test.ts, flaiover/src/lib/viz/explain.ts, flaiover/src/lib/viz/explain.test.ts, "flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts", design/system/flaiover-dashboard.md, docs/users/flaiover.md, flai/internal/metrics/queue_test.go, flai/internal/metrics/testdata/windows.golden.json, flai/internal/statsread/testdata/good-report.json]
after: [S-1008]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 7321
  priced_by: harness
  turns:
    - day: 2026-12-18
      ceremony: 3
      test_runs: 1
      hand_edits: 2
      work: 72
  subagents:
    - type: fork
      runs: 4
      calls: 155
      cost: 13.3688
      last: 2026-12-18T18:56:36Z
  models:
    - model: claude-opus-5-5
      input: 12248
      output: 202336
      cache_read: 53033484
      cache_write: 1074213
      cost: 21.2518
  strategic:
    - kind: planner
      seconds: 272
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 68
          output: 24781
          cache_read: 7410695
          cache_write: 263369
          cost: 4.085
    - kind: orchestrator
      seconds: 183
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 60
          output: 525
          cache_read: 2044490
          cache_write: 297144
          cost: 0.8564
        - model: claude-sonnet-5-5
          input: 4
          output: 27
          cache_read: 13784
          cache_write: 37649
          cost: 0.0434
forecast:
  duration: 2h
  delivery: 2026-12-18T20:17:00Z
  basis: "Its own forecast of 2h; 1st in the pull order with an in-progress limit of 2, with nothing ahead of it."
  by: flai
  at: 2026-12-18T18:00:51Z
finalized:
  by: alex
  at: 2026-12-18T00:27:10Z
---
# S-1009 flai stats and the Charts page report per week every rework of a story waiting for acceptance: each rebase and re-verification, each send-back by cause, and the time it cost

## Goal

The operator can tell from the board's own figures whether the validating lane reduces the rework of stories waiting to land. `flai stats` gains a `rework` section, and the Charts page a Rework chart, which count, per ISO week, every time a story that had already reached the state the acceptance leaves from had to be brought up to date again or sent back, why, and what it cost. The definitions are by the state's role, not its name, so they read today's board (review) and the lane's (validating) alike. The weeks before the lane are the baseline, so this story lands before the lane does.

## Acceptance criteria

- [x] An ADR defines the section and `design/system/metrics.md` gains `## Rework (E-0041)`, with its sources, its line definitions, and its values. It uses the definition of rework that S-1008's ADR gives, and changes no other section's definitions.
- [x] The sources are the serve journal (`close-out` entries of methods `verify.job` and `resolve.job`, and the state jobs of a state's `runs`), the stories' transitions and their send-back reasons, the conflict log (`.flai-cache/conflicts.jsonl`), and the merge queue's event log when there is one. Each event is attributed to one story and one week.
- [x] `rework.weeks[]` gives, per week:
  - `landed`: the stories accepted in the week;
  - `revalidations`: the rebase-and-resolve jobs, state jobs, and merge-queue verifications of a story already in the state the acceptance leaves from, after its first passing verification there, split by who asked (`flai` on its own, the orchestrator, the operator) and by outcome (passed, stopped, failed, interrupted);
  - `revalidations_per_landed`;
  - `sent_back`: the send-backs out of the state the acceptance leaves from, or out of a waiting state before it, split by cause: `conflict` (a rebase stopped), `suite` (a tier failed), `kluster`, `queue` (a red batch bisected to the story), `review` (a pull request's check or reviewer), and `hand` (the operator's or an agent's move);
  - `rework_seconds`: summed over those send-backs, the time from each to the story's next entry into review, so the agent's rework time;
  - `job_seconds`: the summed duration of the week's revalidations, so the machine time spent;
  - `repeated`: the stories landed in the week that needed three or more revalidations, with their IDs.
- [x] `items[].rework` gives each story's `revalidations`, `sent_back` by cause, `rework_seconds`, and `job_seconds`, so the dashboard can list the worst stories.
- [x] `flai stats` prints the section under a `rework` heading, one line per week, and nothing when no source can be read; an unreadable source is warned of on stderr and its values are absent, never 0.
- [x] Run over this repository's history on the host, the section shows, for 2026-11-20 to 2026-12-17, the figures E-0041's Notes give (about 232 jobs for 167 landed, S-0940 with 6 revalidations on 2026-12-11), within the differences the ADR explains. The story's Notes record the weekly figures as the baseline.
- [x] The Charts page draws a Rework chart: bars per week of `sent_back` stacked by cause, `revalidations_per_landed` as a line, and `job_seconds` and `rework_seconds` in hours as a second pair of lines; with a table of the window's stories with the most revalidations. `metrics.md`'s Charts table has its row, and `explain.test.ts` passes.
- [x] `docs/users/flai.md` says what the section reports and how to read it before and after a change to the board.

## Tasks
- T-4273 Write the rework ADR and design/system/metrics.md's Rework (E-0041) section with its sources, lines, values, and Charts row
- T-4274 Compute rework.weeks[] and items[].rework in flai/internal/metrics from the journal, transitions, conflict log, and queue events
- T-4275 Draw the Rework chart and the stories table on the Charts page, with its explainer and its rows in the dashboard docs
- T-4276 Read the rework sources for flai stats, warn of an unreadable one, and print the rework heading, with its docs
- T-4277 Run the rework section over this repository's history on the host, record the weekly baseline in the story's Notes, and accept the ADR

## Notes

- The close-outs section (S-0546) reads only `verify.job`, so rebase-and-resolve jobs (`resolve.job`) are not counted anywhere today: between 2026-11-20 and 2026-12-17 the journal has 29 started, with 8 that failed and 18 that flai serve asked for on its own.
- The merge queue section (S-0404) counts verifications per landing only for the queue; this section counts them whatever brought the story up to date, so its figures can be compared across a change of mechanism.
- Agent rework is timed from transitions rather than from usage, so it can be counted for weeks before usage was recorded per run; the ADR may add cost where a run's usage names its send-back thread.
- `after`: S-1008, whose ADR defines what rework means here. This story should land before S-1013 changes the board, so that the baseline weeks exist; S-1013 names it in `after`.

### Planning

Written by planner-S-1009 on 2026-12-18. The plan is summarised on the plan thread on S-1009.

Touches:

| Touch | Source | Why |
|-------|--------|-----|
| `design/adrs` | declared | Kept as a folder. `flai adr new` numbers and names the ADR file when the story's agent writes it, so no task can name it yet. S-1008, S-1010, and S-1012 add ADRs too, so a number predicted now could be taken. |
| `design/adrs/README.md` | layout | `flai adr new` and `flai adr accept` write the index again. |
| `design/system/metrics.md` | declared | Criterion 1's `## Rework (E-0041)` and criterion 7's Charts row. |
| `flai/internal/metrics/rework.go`, `rework_test.go` | declared | The new section and its tests. |
| `flai/internal/metrics/metrics.go` | declared | The report's `rework` key, `items[].rework`, and the options that carry the sources. |
| `flai/internal/metrics/closeouts.go` | declared | `JournalEntry` lacks `by`, which criterion 3's split by who asked needs. The journal's job entries already carry the story first in `detail` and the requester in `by` (`flai/internal/serve/verifyjob.go`, `statejob.go`), so flai serve needs no change. |
| `flai/internal/metrics/testdata/good.stats.golden.json` | layout | The transitions are always readable, so the golden run gains a `rework` section. |
| `flai/internal/statsread/statsread.go`, `statsread_test.go` | layout | This package reads the journal, the conflict log, and the queue's event log for `flai stats`. It warns of an unreadable source (criterion 5). |
| `flai/cmd/stats.go` | declared | Criterion 5's `rework` heading. |
| `flai/cmd/stats_test.go` | layout | Tests of that heading. |
| `docs/users/flai.md` | declared | Criterion 8. |
| `docs/users/flai-reference.md` | co-change | 15%. It is generated from `stats`'s help, which lists the sections, and `TestReferenceIsCurrent` fails when it lags. |
| `flaiover/src/lib/viz/catalog.ts`, `catalog.test.ts` | declared, layout | The `rework` kind and its title. |
| `flaiover/src/lib/viz/charts.ts`, `charts.test.ts` | declared | `reworkChart`. |
| `flaiover/src/lib/viz/explain.ts`, `explain.test.ts` | declared, layout | The chart's explainer, which `explain.test.ts` ties to `metrics.md`'s anchor and Charts row. |
| `flaiover/src/routes/charts/[kind]/+page.svelte`, `charts.svelte.test.ts` | layout | The page draws each chart's table and its "flai sends no …" note, as it does for `queue`. Criterion 7's stories table goes here. |
| `design/system/flaiover-dashboard.md` | co-change | 11%. Its Views table has a row per chart. |
| `docs/users/flaiover.md` | co-change | 11%. Its Charts table has a row per chart. |

`flai touches suggest` also lists `design/system/flai-cli.md` (45%), `docs/operators/index.md`, `docs/operators/settings.md`, `design/system/workflow.md`, and `template/CHANGELOG.md`. None is added. `flai stats` gains no flag and no setting. `workflow.md` is S-1008's and S-1013's, and the template is unchanged.

`after`: S-1008. This story reads S-1008's ADR, the one that defines rework and the state the acceptance leaves from. Its own ADR and `metrics.md` section build on that definition (criterion 1).

Figures:

- Forecast: 2h, raised from `flai forecast`'s 40m. Its size of 20 counts eight criteria and twelve touches. The closest done story, S-0404, wrote an ADR, a `metrics.md` section, a `flai stats` section, and a chart from one event log, and took 1h14m of agent time. This story reads four sources and attributes each event to one story, adds a table of stories, and runs a baseline over the host's history. Delivery is `flai forecast`'s 2026-12-18T22:19Z plus the 1h20m added.
- Cost of delay: no value yet. Neither S-1009 nor E-0041 has inputs, so `flai cod` cannot work one out. TH-1540 already asks the operator for an input on E-0041 and recommends `time_lost_per_cycle: 4h`, so no second question is asked here. Once the input is set, the value is written on the next plan.

### Baseline: rework before the validating lane

Run on 2026-12-18 in the main checkout on the host, with the flai this story built and the operator's serve journal: `flai stats --since 29d`, whose window starts 2026-11-19T19:21Z. These are the weeks before the lane (ADR-0396, ADR-0394 choice 11). The journal, the conflict log, and the queue log were all read; no warning was given.

| Week | Start | Landed | Revalidations | By who asked | Outcome | Per landed | Sent back | Rework | Job time |
|------|-------|--------|---------------|--------------|---------|------------|-----------|--------|----------|
| 2026-W47 | 2026-11-16 | 4 | 7 | orchestrator 2, operator 5 | passed 2, stopped 4, interrupted 1 | 1.75 | 4 (conflict 4) | 1h19m | 35m |
| 2026-W48 | 2026-11-23 | 31 | 4 | orchestrator 3, operator 1 | passed 3, stopped 1 | 0.13 | 1 (conflict 1) | 14m | 38m |
| 2026-W49 | 2026-11-30 | 13 | 0 | | | 0 | 0 | 0m | 0m |
| 2026-W50 | 2026-12-07 | 81 | 22 | flai 18, operator 2, agent 2 | passed 19, stopped 2, interrupted 1 | 0.27 | 2 (conflict 2) | 28m | 2h42m |
| 2026-W51 | 2026-12-14 | 40 | 0 | | | 0 | 0 | 0m | 0m |

Repeated, three or more revalidations: S-0811 with 3 in 2026-W48; S-0905 with 6, S-0940 with 6, and S-0915 with 3 in 2026-W50. S-0940's `items[].rework`: 6 revalidations, no send-back, 1h45m of job time.

In all: 169 landed, 33 revalidations, 0.20 per landed, 7 send-backs, all `conflict`, 2h02m of rework, and 3h55m of job time. The journal's 232 jobs from 2026-11-20 to 2026-12-17 are 203 close-outs and 29 rebase-and-resolve jobs; ADR-0396 § Where the figures differ from E-0041's Notes says why the section counts fewer.

### Accepted by the orchestrator

- Verified: a35a0180ab4284bcc0aa2dec20ca843a865d01c4
- At: 2026-12-18T20:05:03Z

Verdict: Pass. Every acceptance criterion is met by the diff, every changed file is under the story's touches, and the close-out passed at the head commit.
- 1: design/adrs/0396-flai-stats-reports-per-week-under-rework-the-revalidations-of-each-story.md, design/adrs/README.md, design/system/metrics.md
- 2: design/system/metrics.md, flai/internal/metrics/rework.go, flai/internal/metrics/closeouts.go, flai/internal/statsread/statsread.go
- 3: flai/internal/metrics/rework.go, flai/internal/metrics/metrics.go, flai/internal/metrics/rework_test.go, flai/internal/metrics/testdata/good.stats.golden.json, flai/internal/metrics/testdata/windows.golden.json, flai/internal/metrics/queue_test.go
- 4: flai/internal/metrics/rework.go, flai/internal/metrics/metrics.go, flai/internal/statsread/testdata/good-report.json
- 5: flai/cmd/stats.go, flai/cmd/stats_test.go, flai/internal/statsread/statsread.go, flai/internal/statsread/statsread_test.go, docs/users/flai-reference.md
- 6: design/adrs/0396-flai-stats-reports-per-week-under-rework-the-revalidations-of-each-story.md, design/system/metrics.md
- 7: flaiover/src/lib/viz/catalog.ts, flaiover/src/lib/viz/catalog.test.ts, flaiover/src/lib/viz/charts.ts, flaiover/src/lib/viz/charts.test.ts, flaiover/src/lib/viz/explain.ts, flaiover/src/lib/viz/explain.test.ts, flaiover/src/routes/charts/[kind]/+page.svelte, flaiover/src/routes/charts/[kind]/charts.svelte.test.ts, design/system/metrics.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md
- 8: docs/users/flai.md
