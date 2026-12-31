---
id: S-1106
type: story
nature: improvement
title: The close-out runs TestNoSourceFileIsOver2000Lines only when the branch changes flai/internal/check, so a file grown past 2,000 lines is found only in the validating lane
status: done
owner: alex
created: 2026-12-30T15:04:57Z
updated: 2026-12-31T06:57:35Z
transitions:
  - to: ready
    at: 2026-12-31T04:42:10Z
    by: alex
  - to: in-progress
    at: 2026-12-31T05:14:45Z
    by: agent-S-1106
  - to: review
    at: 2026-12-31T06:35:36Z
    by: agent-S-1106
  - to: validate
    at: 2026-12-31T06:49:14Z
    by: flai
  - to: done
    at: 2026-12-31T06:57:35Z
    by: alex
blocked:
  - from: 2026-12-31T05:14:48Z
    until: 2026-12-31T06:23:52Z
    reason: awaiting the operator on TH-1787
  - from: 2026-12-31T06:24:53Z
    until: 2026-12-31T06:25:28Z
    reason: awaiting the operator on TH-1787
tags: [cli, tests]
topics: [testing, docs]
touches: [system-flow.yaml, flai/internal/verify/select_test.go, flai/internal/verify/newcommits_test.go, flai/cmd/suites_e2e_test.go, design/system/flai-cli.md, design/system/devex.md, design/system/project-manifest.md, design/system/workflow.md, design/conventions/tooling.md, design/issues/I-0598-the-close-out-runs-testnosourcefileisover2000lines-only-when-the-branch-changes.md, design/issues/summary.md, design/workflows/board.md, docs/operators/index.md]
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
  seconds: 848
  priced_by: harness
  turns:
    - day: 2026-12-31
      ceremony: 1
      test_runs: 4
      work: 25
  subagents:
    - type: verifier
      runs: 2
      calls: 9
      cost: 0.5428
      last: 2026-12-31T06:34:54Z
  models:
    - model: claude-opus-5-6
      input: 1801
      output: 32067
      cache_read: 6472068
      cache_write: 521919
      cost: 6.1183
    - model: claude-sonnet-5-6
      input: 22
      output: 10796
      cache_read: 461181
      cache_write: 155482
      cost: 0.5428
  strategic:
    - kind: planner
      seconds: 161
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 26
          output: 16324
          cache_read: 2337127
          cache_write: 235328
          cost: 2.6766
    - kind: orchestrator
      seconds: 222
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 32
          output: 229
          cache_read: 1127098
          cache_write: 198438
          cost: 1.6859
        - model: claude-sonnet-5-6
          input: 14
          output: 118
          cache_read: 278938
          cache_write: 67984
          cost: 0.1827
cost_of_delay:
  inputs:
    time_lost_per_cycle: 25m
    by: flai
    at: 2026-12-30T15:04:57Z
  value: 62.5
  by: planner-S-1106
  at: 2026-12-30T15:21:27Z
forecast:
  duration: 33m
  delivery: 2026-12-31T06:06:00Z
  basis: "Its own forecast of 33m; 1st in the pull order with an in-progress limit of 2, behind S-1099."
  by: flai
  at: 2026-12-31T05:14:23Z
finalized:
  by: alex
  at: 2026-12-31T04:42:06Z
evidence:
  - criterion: The cause I-0598 describes no longer occurs, with a test that reproduces it where one fits
    commit: 07ea8856d0dabb75006681ef117a7ae58c6bd2d4
    files: [system-flow.yaml, flai/internal/verify/select_test.go, flai/cmd/suites_e2e_test.go]
    test: "TestRepositoryCloseOutRunsTheSourceSizeGuardForAnyGoSource, TestTheSourceSizeTierNamesTheGuard, and TestRepositoryCloseOutStopsAtAFileOverTheSourceSizeLimit: failed before the tier, pass with it"
    by: agent-S-1106
    at: 2026-12-31T06:35:32Z
  - criterion: "I-0598 is closed with `flai issue close I-0598 --reason` saying what fixed it"
    commit: 07ea8856d0dabb75006681ef117a7ae58c6bd2d4
    files: [design/issues/I-0598-the-close-out-runs-testnosourcefileisover2000lines-only-when-the-branch-changes.md, design/issues/summary.md]
    test: "flai check --strict in the close-out S-1106-20261231T063449Z; I-0598 closed with its reason by flai issue close"
    by: agent-S-1106
    at: 2026-12-31T06:35:32Z
---
# S-1106 The close-out runs TestNoSourceFileIsOver2000Lines only when the branch changes flai/internal/check, so a file grown past 2,000 lines is found only in the validating lane

## Goal

This story remediates [I-0598](../../../design/issues/I-0598-the-close-out-runs-testnosourcefileisover2000lines-only-when-the-branch-changes.md), "The close-out runs TestNoSourceFileIsOver2000Lines only when the branch changes flai/internal/check, so a file grown past 2,000 lines is found only in the validating lane". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0598 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0598 is closed with `flai issue close I-0598 --reason` saying what fixed it

## Tasks
- T-4769 A source-size tier runs the 2,000-line guard for every changed Go file under flai/, with tests that reproduce I-0598
- T-4770 The design and the tooling convention name the source-size tier, and I-0598 is closed with what fixed it

## Notes

Cost of delay inputs set by flai from I-0598. time_lost_per_cycle 25m: 25m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T10:18:16Z, 0.2 days before this story; under one cycle counts as one).

### Planning

Proposed solution, to be confirmed on TH-1787 before T-4769 is built: a test tier `source-size` in `system-flow.yaml` that runs `TestNoSourceFileIsOver2000Lines` by name for any changed Go file under `flai/` that is not a test.

The story declared no touches. Where each came from:

| Touch | Source |
|-------|--------|
| `system-flow.yaml` | Layout: holds the test tiers |
| `flai/internal/verify/select_test.go` | Layout: holds the tests of this repository's own tiers |
| `flai/internal/verify/newcommits_test.go`, `flai/cmd/suites_e2e_test.go` | Layout: each lists the tiers a Go change runs here, so a new tier fails them |
| `design/system/flai-cli.md` | Design: states the 2,000-line limit and the test that holds it |
| `design/system/devex.md`, `design/conventions/tooling.md` | Design: describe each tier |
| `design/system/project-manifest.md`, `design/system/workflow.md` | Co-change and design: list the tiers by suite, and a close-out's Go tests |
| The I-0598 file, `design/issues/summary.md` | Criterion 2: closing the issue writes both |

No touch is a folder. `flai/internal/check/sourcesize_test.go` is left out because the guard stays as it is. The other files co-change lists, such as `docs/users/flai.md`, are left out because no command or setting of flai changes.

- **Forecast, 33m:** raised from flai's 28m. S-0592, S-0644, and S-0979 each added or widened one test tier here, and took 25m, 33m, and 41m of agent time. The delivery moves by the same 5 minutes.
- **Cost of delay, 62.50 USD a week:** flai's figure, unchanged: 25m a cycle at 150 USD an hour, one cycle a week.
- 2026-12-31T06:49:14Z: moved to validate: approved by alex at 2026-12-31T06:48:12Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
