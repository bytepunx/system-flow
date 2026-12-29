---
id: S-1080
type: story
nature: remediation
title: "flaiover's writes test of the built flai fails at random with \"the run could not be recorded before acting\""
status: backlog
owner: alex
created: 2026-12-29T17:26:44Z
updated: 2026-12-29T19:05:24Z
transitions: []
tags: [dashboard]
topics: [dashboard, testing]
touches: [flaiover/src/lib/server/writes.test.ts, design/issues/I-0543-flaiover-s-writes-test-of-the-built-flai-fails-at-random-with-the-run-could-not.md, design/issues/I-0544-flaiover-s-whole-suite-close-out-fails-at-random-in-save-test-ts-with-500-where.md, design/issues/summary.md]
after: [S-1079]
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
      seconds: 128
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 47
          output: 33721
          cache_read: 5936880
          cache_write: 385744
          cost: 4.9479
    - kind: orchestrator
      seconds: 65
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 5
          output: 80
          cache_read: 346696
          cache_write: 41271
          cost: 0.4726
cost_of_delay:
  inputs:
    time_lost_per_cycle: 46m
    by: flai
    at: 2026-12-29T17:26:44Z
  value: 0
  by: planner-S-1080
  at: 2026-12-29T17:32:56Z
forecast:
  duration: 17m
  delivery: 2026-12-30T10:10:00Z
  basis: "Its own forecast of 17m; 24th in the pull order with an in-progress limit of 4, behind S-1014, S-1070, S-1071, S-1075, S-1078, S-1079, S-1067, S-1073, S-0241, S-1068, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054 and S-1055."
  by: flai
  at: 2026-12-29T19:05:24Z
finalized:
  by: alex
  at: 2026-12-29T17:30:50Z
---
# S-1080 flaiover's writes test of the built flai fails at random with "the run could not be recorded before acting"

## Goal

This story remediates [I-0543](../../../design/issues/I-0543-flaiover-s-writes-test-of-the-built-flai-fails-at-random-with-the-run-could-not.md), "flaiover's writes test of the built flai fails at random with "the run could not be recorded before acting"". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0543 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0543 is closed with `flai issue close I-0543 --reason` saying what fixed it

## Tasks
- T-4631 A test makes several writes at once through the built flai and gets each write's own answer
- T-4632 I-0543 is closed, and I-0544 with it when its tests pass at once

## Notes

Cost of delay inputs set by flai from I-0543. time_lost_per_cycle 46m: 23m per occurrence × 2 occurrences ÷ 1 cycle of 168h (first reported 2026-12-25T01:53:52Z, 4.6 days before this story; under one cycle counts as one).

### Planning

Planned by planner-S-1080 on 2026-12-29, against main at 4bea9e01b.

The solution proposed: S-1079 fixes the cause, and this story proves it for I-0543 and closes the issue. I-0543's second instance names two fixes, a configuration of the tests' own and a write that is safe across processes. They are S-1079's T-4625 and T-4621, so this story builds neither again.

What S-1079 leaves is a test of the symptom. T-4621 tests the records in Go, T-4625 tests that the shared configuration is left alone, and T-4626 checks the write tests at once by hand. None keeps a test in which writes through `flai hostapi`, made at once, each get their own answer. T-4631 adds it.

TH-1712 proposes to fold this story into S-1079 and cancel it. This plan is for the case that it is kept.

After S-1079: this story reads its change on main. T-4631's test passes only with the lock S-1079 puts on `serve/requests.json`, and it uses the configuration S-1079's `testing.ts` gives each test file. T-4632 reads what T-4626 recorded.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `writes.test.ts` | Goal: I-0543 names the test that fails |
| I-0543's file and `design/issues/summary.md` | Criterion 2 |
| I-0544's file | Design: I-0543's second instance says the same cause covers it |

Not taken: `testing.ts` and `requests.go`, which S-1079 changes, and the co-changes of the three files, led by `writes.go` and `writes_test.go` in `flai/internal/hostapi`. They changed with new write methods, and this story adds none.

No folder touch.

Tasks in two layers: T-4631, then T-4632, whose reason names the test and what it showed.

Figures:

- Forecast 17m, as `flai forecast` works it out at size 6 (2 criteria, 4 touches). It stands: one test and one or two issues to close. Before the touches were written it said 6m, at size 2. Delivery is flai's.
- Cost of delay 0, adjusted from the 115.00 USD a week `flai cod` works out from 46m of time lost per cycle. This story cannot start before S-1079 is done, and from then on the 46m is no longer lost. At 115.00 USD and 17m it would be ordered ahead of stories that still save something. The input is unchanged.
