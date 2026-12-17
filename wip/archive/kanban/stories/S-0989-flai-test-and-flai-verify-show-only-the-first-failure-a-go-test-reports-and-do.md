---
id: S-0989
type: story
nature: improvement
title: flai test and flai verify show only the first failure a Go test reports, and do not say there were more, so a table test with several wrong rows is fixed one row per run
status: done
owner: alex
created: 2026-12-17T08:26:31Z
updated: 2026-12-17T09:09:03Z
transitions:
  - to: ready
    at: 2026-12-17T08:34:11Z
    by: assistant-c-20261217T082810Z-f9ac7c
  - to: in-progress
    at: 2026-12-17T08:36:12Z
    by: agent-S-0989
  - to: review
    at: 2026-12-17T09:07:16Z
    by: agent-S-0989
  - to: done
    at: 2026-12-17T09:09:03Z
    by: orchestrator
tags: [flai, testing]
topics: [testing]
touches: [flai/internal/verify/gotest.go, flai/internal/verify/parse_test.go, flai/internal/verify/testdata/go-test-errors.json, design/system/project-manifest.md, docs/users/flai.md, design/issues/I-0497-flai-test-and-flai-verify-show-only-the-first-failure-a-go-test-reports-and-do.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1874
  priced_by: harness
  turns:
    - day: 2026-12-17
      ceremony: 2
      test_runs: 2
      work: 43
  models:
    - model: claude-opus-5-5
      input: 104
      output: 17814
      cache_read: 11782523
      cache_write: 298034
      cost: 5.0975
  strategic:
    - kind: planner
      seconds: 35
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 64
          output: 281
          cache_read: 5373335
          cache_write: 78568
          cost: 0.3719
        - model: claude-opus-5-5
          input: 151
          output: 12984
          cache_read: 13120531
          cache_write: 166761
          cost: 4.6172
    - kind: orchestrator
      seconds: 123
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 26
          output: 265
          cache_read: 933034
          cache_write: 121243
          cost: 0.3797
        - model: claude-sonnet-5-5
          input: 10
          output: 59
          cache_read: 129477
          cache_write: 46126
          cost: 0.1474
cost_of_delay:
  inputs:
    time_lost_per_cycle: 25m
    by: flai
    at: 2026-12-17T08:26:31Z
  value: 62.5
  by: planner-S-0989
  at: 2026-12-17T08:31:53Z
forecast:
  duration: 25m
  delivery: 2026-12-17T11:16:00Z
  basis: flai forecast's 20m (median 129 s per size unit over 53 medium improvement stories, size 9) raised to the 25m S-0782 took for the same parser's crash case, with a fixture, a test, a design sentence, and an issue close.
  by: planner-S-0989
  at: 2026-12-17T08:31:53Z
finalized:
  by: system-flow
  at: 2026-12-17T08:34:01Z
---
# S-0989 flai test and flai verify show only the first failure a Go test reports, and do not say there were more, so a table test with several wrong rows is fixed one row per run

## Goal

This story remediates [I-0497](../../../design/issues/I-0497-flai-test-and-flai-verify-show-only-the-first-failure-a-go-test-reports-and-do.md), "flai test and flai verify show only the first failure a Go test reports, and do not say there were more, so a table test with several wrong rows is fixed one row per run". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0497 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0497 is closed with `flai issue close I-0497 --reason` saying what fixed it

## Tasks
- T-4161 go-test-json gives each failure a failing Go test prints as a finding of its own
- T-4167 The manifest design and flai test's guide say a failing Go test gives a finding per failure
- T-4169 Close I-0497 with what fixed it

## Notes

Cost of delay inputs set by flai from I-0497. time_lost_per_cycle 25m: 25m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-16T17:37:10Z, 0.6 days before this story; under one cycle counts as one).

### Planning

Proposed fix: `go-test-json` gives each failure a failing Go test prints, its `file:line` and the lines indented under it, as a finding of its own. The existing `--max` cap and `Omitted` count then cover them, so a table test's wrong rows show in one run. The issue named a second choice, a count of the test's other failures in the one finding. It is not taken, because the agent would still fix one row per run, only knowing more remain.

Touches:

| Path | Source | Why |
|------|--------|-----|
| `flai/internal/verify/gotest.go` | design, co-change | `testFailed`, `firstMatch`, and `continuation`, which the issue names; S-0540 and S-0782 changed it for the same parser |
| `flai/internal/verify/parse_test.go` | co-change | the format table's test cases; S-0540 and S-0782 added theirs there |
| `flai/internal/verify/testdata/go-test-errors.json` | layout | a new fixture beside `go-test-crash.json` and `go-test-timeout.json`, as S-0540 and S-0782 added theirs |
| `design/system/project-manifest.md` | co-change, design | the `format` bullet that says what `go-test-json` finds; both earlier stories added a sentence there |
| `docs/users/flai.md` | design | § `flai test`, the paragraph on the answer's findings (`documentation.md`: command docs change with the command) |
| the I-0497 issue file | declared by criterion 2 | the issue the story closes |
| `design/issues/summary.md` | layout | regenerated when the issue closes |

`flai touches suggest` listed only hub documents, such as `design/system/flai-cli.md`, `docs/operators/settings.md`, and `docs/users/flai-reference.md`, by co-change. None says anything about a test's first failure. The help text of `flai test` and `flai verify` speaks of findings, so the generated reference does not change. None is a touch. No folder touch is kept. No `after`: the story reads no other open story's output.

Forecast 25m. `flai forecast` gave 20m with the touches written: median 129 s per size unit over 53 medium improvement stories, size 9. It is raised to the 25m (1,483 s) S-0782 took for the same parser's crash case, a change of the same shape. Delivery moves 5 minutes with it.

Cost of delay 62.50 USD a week, as `flai cod` gives it from the inputs flai set from I-0497: 25m lost per 168h cycle at 150 USD an hour. It stands. The one instance cost three Go-tier runs of 7 to 12 minutes each, which fits 25m.

### Accepted by the orchestrator

- Verified: b141c758959d4deabf963f2ecf0dd891439614b3
- At: 2026-12-17T09:09:03Z

Verdict: pass at b141c758959d4deabf963f2ecf0dd891439614b3
- 1: flai/internal/verify/gotest.go, flai/internal/verify/parse_test.go, flai/internal/verify/testdata/go-test-errors.json, design/system/project-manifest.md, docs/users/flai.md
- 2: design/issues/I-0497-flai-test-and-flai-verify-show-only-the-first-failure-a-go-test-reports-and-do.md, design/issues/summary.md
