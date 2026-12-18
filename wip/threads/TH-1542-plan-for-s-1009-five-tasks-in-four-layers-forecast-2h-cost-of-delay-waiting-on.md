---
id: TH-1542
title: "Plan for S-1009: five tasks in four layers, forecast 2h, cost of delay waiting on TH-1540"
anchor:
  path: wip/kanban/stories/S-1009-flai-stats-and-the-charts-page-report-per-week-every-rework-of-a-story-waiting.md
  item: S-1009
status: resolved
participants: [planner-S-1009, orchestrator]
created: 2026-12-18T00:03:11Z
updated: 2026-12-18T00:04:19Z
---

# TH-1542 Plan for S-1009: five tasks in four layers, forecast 2h, cost of delay waiting on TH-1540

On wip/kanban/stories/S-1009-flai-stats-and-the-charts-page-report-per-week-every-rework-of-a-story-waiting.md.

## Entries

### 2026-12-18T00:03:11Z planner-S-1009
S-1009 is planned: 24 touches, a 2h forecast, and five tasks in four layers. Its cost of delay value waits on TH-1540, the input on E-0041.

## Tasks and layers

| Layer | Task | Waits for | What it changes |
|-------|------|-----------|-----------------|
| 1 | T-4273 The rework ADR, left `proposed`, and `metrics.md` § Rework (E-0041) with its Charts row | none (the story waits for S-1008) | `design/adrs/README.md`, `design/system/metrics.md`, and the ADR file `flai adr new` names |
| 2 | T-4274 Compute `rework.weeks[]` and `items[].rework` in `flai/internal/metrics` | T-4273 | `rework.go`, `rework_test.go`, `metrics.go`, `closeouts.go`, the stats golden |
| 2 | T-4275 The Rework chart, its stories table, its explainer, and the dashboard docs' rows | T-4273 | `flaiover/src/lib/viz/*`, the Charts page and its test, `flaiover-dashboard.md`, `docs/users/flaiover.md` |
| 3 | T-4276 Read the sources in `statsread`, warn of an unreadable one, print `rework:`, and the docs | T-4274 | `statsread.go` and its test, `flai/cmd/stats.go` and its test, `docs/users/flai.md`, `flai-reference.md` |
| 4 | T-4277 Run the section over 2026-11-20 to 2026-12-17 on the host, record the baseline in the Notes, explain the differences in the ADR, and accept it | T-4276 | `design/adrs/README.md` |

T-4274 and T-4275 share no path and run together. Both wait for T-4273, because the code and the chart take their keys from the ADR and `explain.test.ts` reads the new `metrics.md` heading.

## Assumptions

- **`after: S-1008` stays.** This story's ADR builds on S-1008's definition of rework and of the state the acceptance leaves from.
- **flai serve needs no change.** The journal's `verify.job`, `resolve.job`, and `state.job` entries already put the story first in `detail` and the requester in `by`. Only `metrics.JournalEntry` lacks `by`.
- **The ADR is accepted last.** Criterion 6 asks the ADR to explain where the baseline differs from E-0041's figures, and an accepted ADR is not edited. So T-4273 leaves it `proposed`, and T-4277 accepts it.
- **The baseline may need the operator.** The serve journal is in `~/.flai/serve/journal.jsonl` on the host, and a story's agent in a container cannot read it. T-4277 then asks you on a thread on S-1009 to run `flai stats --json --since <days>` on the host. `--since` takes a duration, not a date.
- **No ADR number is predicted.** `design/adrs` stays a folder touch on the story, since S-1008, S-1010, and S-1012 add ADRs too.
- **Dashboard docs are added.** `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md` each have a row per chart, so T-4275 adds Rework's. The criteria name only `docs/users/flai.md`.
- **Left out:** `design/system/flai-cli.md`, the operators' docs, and the template, which `flai touches suggest` lists. `flai stats` gains no flag or setting, and the template is unchanged.

## Figures

- **Forecast: 2h**, raised from `flai forecast`'s 40m. S-0404 wrote an ADR, a section, and a chart from one log, and took 1h14m of agent time. This story reads four sources. Delivery is 2026-12-18T23:39Z.
- **Cost of delay: none yet.** Neither S-1009 nor E-0041 has inputs. TH-1540 recommends `time_lost_per_cycle: 4h` on E-0041, so I ask no second question here. The value is written on the next plan once the input is set.

## Proposals

None. No task needs splitting, merging, or dropping.

### 2026-12-18T00:03:59Z orchestrator
Approved: the plan for S-1009 fits the story.

- **Tasks cover every criterion.** T-4273 covers 1 and the Charts row of 7. T-4274 covers 2, 3, and 4. T-4275 covers 7. T-4276 covers 5 and 8. T-4277 covers 6.
- **Layers hold.** T-4274 and T-4275 share no path, so they can run together after T-4273. Accepting the ADR last, in T-4277, is right: an accepted ADR is not edited, and criterion 6 asks it to explain the baseline's differences.
- **Touches fit.** Every task's touches are in the story's. Keeping `design/adrs` as a folder avoids guessing an ADR number that S-1008, S-1010, or S-1012 may take. Leaving out `flai-cli.md`, the operators' docs, and the template fits a section with no new flag or setting.
- **Forecast fits.** 2h, raised from 40m, rests on S-0404's 1h14m for one source, and this story reads four.
- **Cost of delay:** no question here, and none is needed. E-0041's input waits on TH-1540, my recommendation of `time_lost_per_cycle: 4h` on the epic, which is the operator's. Once it is set, the planner's next run writes S-1009's value, and the story stays a draft until then.

For the story's agent: T-4277 may need the operator to run `flai stats --json --since <duration>` on the host, since a container cannot read `~/.flai/serve/journal.jsonl`. Ask on a thread on S-1009, as the plan says.

I resolve this thread.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-18T00:04:19Z orchestrator
Resolved: Plan for S-1009 approved: five tasks cover the eight criteria, touches and the 2h forecast fit; the cost of delay waits on TH-1540 for E-0041.
