---
id: S-0915
type: story
nature: improvement
title: Each entry flai serve writes on the starved board's thread starts the orchestrator, which leaves a flai serve notice alone and finds nothing to plan or promote
status: done
owner: alex
created: 2026-12-09T00:06:25Z
updated: 2026-12-09T15:31:11Z
transitions:
  - to: ready
    at: 2026-12-09T05:12:09Z
    by: alex
  - to: in-progress
    at: 2026-12-09T05:36:23Z
    by: agent-S-0915
  - to: review
    at: 2026-12-09T06:14:47Z
    by: agent-S-0915
  - to: done
    at: 2026-12-09T15:31:11Z
    by: orchestrator
tags: [flai, template]
topics: [orchestration, threads]
touches: [design/adrs, design/adrs/README.md, design/system/strategic-agents.md, design/system/workflow.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md, docs/users/flai.md, flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/threads/threads.go, design/issues/I-0445-each-entry-flai-serve-writes-on-the-starved-board-s-thread-starts-the.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2316
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 3
      work: 33
  models:
    - model: claude-opus-5-5
      input: 204
      output: 49109
      cache_read: 11152204
      cache_write: 557043
      cost: 6.8644
  strategic:
    - kind: planner
      seconds: 22
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 30
          output: 4759
          cache_read: 2503717
          cache_write: 48265
          cost: 0.9339
    - kind: orchestrator
      seconds: 149
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 46
          output: 2434
          cache_read: 1970026
          cache_write: 253192
          cost: 1.4377
        - model: claude-sonnet-5-5
          input: 16
          output: 1900
          cache_read: 103299
          cache_write: 85097
          cost: 0.1798
    - kind: analyzer
      seconds: 126
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 21
          output: 12275
          cache_read: 2106469
          cache_write: 66189
          cost: 1.9715
        - model: claude-haiku-5-5
          input: 34
          output: 14650
          cache_read: 1748436
          cache_write: 62912
          cost: 0.1056
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-09T00:06:25Z
  value: 25
  by: planner-S-0915
  at: 2026-12-09T05:09:16Z
forecast:
  duration: 1h30m
  delivery: 2026-12-09T07:36:00Z
  basis: "Its own forecast of 1h30m; 1st in the pull order with an in-progress limit of 3, behind S-0896, S-0903 and S-0908."
  by: flai
  at: 2026-12-09T05:12:15Z
finalized:
  by: alex
  at: 2026-12-09T05:12:01Z
---
# S-0915 Each entry flai serve writes on the starved board's thread starts the orchestrator, which leaves a flai serve notice alone and finds nothing to plan or promote

## Goal

This story remediates [I-0445](../../../design/issues/I-0445-each-entry-flai-serve-writes-on-the-starved-board-s-thread-starts-the.md), "Each entry flai serve writes on the starved board's thread starts the orchestrator, which leaves a flai serve notice alone and finds nothing to plan or promote", which the analysis in [2026-12-07-all.md](../../../design/analysis/2026-12-07-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0445 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0445 is closed with `flai issue close I-0445 --reason` saying what fixed it

## Tasks
- T-3891 Record in an ADR that a thread awaiting the operator starts the orchestrator only when its newest entry is by a story's agent or a planner, and say so in the design
- T-3895 The awaits-orchestrator condition passes over a thread awaiting the operator whose newest entry is by neither a story's agent nor a planner, with a test that reproduces I-0445, and close I-0445
- T-3896 Say in the roles README, its template copy, and the user guide which threads awaiting the operator the awaits-orchestrator condition holds for

## Notes

The analyzer found I-0445: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0445. time_lost_per_cycle 10m carried over from I-0445's Impact section. Its Impact time_lost_per_cycle was taken rather than the 1m derived from its cost and count.

Strategic usage carried over from I-0445: analyzer 2m6s, 2.0771 USD.

### Planning

Proposed remedy, from I-0445's instance: the cause is the trigger, not the thread. `inbox.Summarize` marks a thread whose newest entry is by `flai serve` as awaiting the operator, which ADR-0285 §6 wants so the dashboard and the reminder show the starved board. The orchestrator's `{event: thread, when: awaits-orchestrator}` then matches on that flag alone (`flai/internal/serve/orchestrate_reasons.go`, `occurrenceOf`; `flai/internal/roles/conditions.go`) and never reads the entry's author, though the convention tells the run to leave such a thread alone. So `awaits-orchestrator` should hold for a thread awaiting the operator only when its newest entry is by a story's agent or a planner, the threads the orchestrator may answer; a thread that awaits the orchestrator itself still starts it. The thread still awaits the operator everywhere else. The same filter covers every other thread `flai serve` writes as `flai serve` (forge, upgrade, merge queue, verify job, restarts, budget, checks), which the orchestrator leaves alone for the same rule.

Tasks, in two layers: T-3891 (the ADR and the design) first; then T-3895 (the condition, the test, and the issue's close) and T-3896 (the roles README, its template copy, the user guide, and the template changelog) together, as they share no path.

Tags: `flai` and `template`, since the change ships in flai and in the template's copy of the roles README. Topics: `orchestration` and `threads`, the topics of ADR-0285 and ADR-0321 that the change refines.

Touches, and where each came from (`flai touches suggest S-0915` listed nothing while the story declared no touches; run again on these, its co-change list was hub documents such as `design/system/flai-cli.md` and the operators guide, which the change does not reach, so only `design/issues/summary.md` was taken from it):

- `design/adrs/` (layout): a folder touch kept on purpose. The story adds one ADR, refining ADR-0211 and ADR-0285, whose number and slug `flai adr new` gives only when it is written, so no task can name the file yet.
- `design/adrs/README.md` (layout): the ADR index flai regenerates.
- `design/system/strategic-agents.md` (design): § The orchestrator › Starting and stopping it, the trigger table's `awaits-orchestrator` and `ready-empty` rows.
- `design/system/workflow.md` (design): § Cadence, the starved board's paragraphs that say the orchestrator leaves the thread alone.
- `design/workflows/roles/README.md` and `template/root/design/workflows/roles/README.md` (design, layout): the condition table's `awaits-orchestrator` row, in the project and in the template.
- `template/CHANGELOG.md` (layout): the template's entry for the README change.
- `docs/users/flai.md` (design): the trigger paragraph that defines `awaits-orchestrator`.
- `flai/internal/serve/orchestrate_reasons.go`, `flai/internal/roles/conditions.go`, `flai/internal/threads/threads.go` (layout, from the explorer's reading): the reason path, the condition, and a helper telling a story's agent or a planner by name.
- `flai/internal/serve/orchestrate_reasons_test.go`, `flai/internal/serve/starved_test.go`, `flai/internal/roles/conditions_test.go` (layout): the test that reproduces I-0445 and the condition's table.
- `design/issues/I-0445-each-entry-flai-serve-writes-on-the-starved-board-s-thread-starts-the.md` (goal) and `design/issues/summary.md` (co-change, 5%): closed by criterion 2, which regenerates the summary.

Forecast: `flai forecast S-0915` gave 32m, 112 s a unit of size over 211 done improvement stories, times size 17 (2 criteria, 15 touches). Raised to 1h30m: S-0893 and S-0888, each an ADR, code, tests, the template, and docs like this one, took 47m and 80m from in-progress to review, close-out included. Delivery moved by the same 58m, to 2026-12-09T11:01:00Z.

Cost of delay: `flai cod S-0915` gave 25 USD a week from the input alone, 10m lost per 168h cycle at 150 USD an hour. It stands: I-0445's eleven runs in five days, at under a minute each, fit 10m a week. The input is flai's from I-0445 and is left as it is.

After: none. No other story writes something this one reads.

### Accepted by the orchestrator

- Verified: b0b3163b8cd1535ce868fef89d19e492a6e39de5
- At: 2026-12-09T15:31:11Z

Verdict: pass — close-out passed every step at b0b3163; diff meets both criteria.
- 1: flai/internal/roles/conditions.go, flai/internal/serve/orchestrate_reasons.go, flai/internal/threads/threads.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/roles/conditions_test.go
- 2: design/issues/I-0445-each-entry-flai-serve-writes-on-the-starved-board-s-thread-starts-the.md, design/issues/summary.md
