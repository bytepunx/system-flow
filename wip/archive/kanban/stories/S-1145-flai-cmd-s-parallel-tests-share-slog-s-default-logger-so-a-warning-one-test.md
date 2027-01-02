---
id: S-1145
type: story
nature: remediation
title: flai/cmd's parallel tests share slog's default logger, so a warning one test logs is written to another test's buffer and the race tier fails now and then
status: done
owner: alex
created: 2027-01-02T08:59:03Z
updated: 2027-01-02T10:06:34Z
transitions:
  - to: ready
    at: 2027-01-02T09:04:22Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-02T09:04:33Z
    by: agent-S-1145
  - to: review
    at: 2027-01-02T09:46:24Z
    by: agent-S-1145
  - to: validate
    at: 2027-01-02T09:55:08Z
    by: flai
  - to: done
    at: 2027-01-02T10:06:34Z
    by: orchestrator
tags: [cli, tests]
topics: [testing, logging]
touches: [flai/cmd/root.go, flai/cmd/root_test.go, design/issues/I-0634-flai-cmd-s-parallel-tests-share-slog-s-default-logger-so-a-warning-one-test.md, design/issues/summary.md]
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
  seconds: 2365
  priced_by: harness
  turns:
    - day: 2027-01-02
      test_runs: 4
      work: 47
  subagents:
    - type: verifier
      runs: 1
      calls: 6
      cost: 0.3324
      last: 2027-01-02T09:42:28Z
  models:
    - model: claude-opus-5-6
      input: 108
      output: 25566
      cache_read: 12582148
      cache_write: 583184
      cost: 7.6937
    - model: claude-sonnet-5-6
      input: 14
      output: 8905
      cache_read: 310390
      cache_write: 84909
      cost: 0.3324
  strategic:
    - kind: planner
      seconds: 197
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 36
          output: 17728
          cache_read: 3624756
          cache_write: 266474
          cost: 3.2114
    - kind: orchestrator
      seconds: 253
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 40
          output: 357
          cache_read: 2151493
          cache_write: 216783
          cost: 3.0256
cost_of_delay:
  inputs:
    time_lost_per_cycle: 20m
    by: flai
    at: 2027-01-02T08:59:03Z
  value: 50
  by: planner-S-1145
  at: 2027-01-02T09:02:50Z
forecast:
  duration: 15m
  delivery: 2027-01-04T03:27:00Z
  basis: "flai's 7m, from four small remediation stories at size 6, raised to 15m for the runs under the race detector before and after the fix and the whole race tier, about 5m by itself; 29th in the pull order with an in-progress limit of 2."
  by: planner-S-1145
  at: 2027-01-02T09:02:50Z
finalized:
  by: orchestrator
  at: 2027-01-02T09:04:18Z
evidence:
  - criterion: The cause I-0634 describes no longer occurs, with a test that reproduces it where one fits
    commit: 31e3f22744a401176851fc4217a3488ed45fb133
    files: [flai/cmd/root.go, flai/cmd/root_test.go]
    test: "TestACommandATestRunsLeavesTheDefaultLoggerAlone and TestACommandLineThatFailsLogsOneFatalEventAndLeavesTheDefaultLoggerAlone fail on the code before the fix and pass on it; flai test race passed on the fix"
    by: agent-S-1145
    at: 2027-01-02T09:46:15Z
  - criterion: "I-0634 is closed with `flai issue close I-0634 --reason` saying what fixed it"
    commit: 31e3f22744a401176851fc4217a3488ed45fb133
    files: [design/issues/I-0634-flai-cmd-s-parallel-tests-share-slog-s-default-logger-so-a-warning-one-test.md, design/issues/summary.md]
    test: "flai issue close I-0634 --reason exited 0; the issue reads status: closed with the reason, and the close-out's flai check passed"
    by: agent-S-1145
    at: 2027-01-02T09:46:15Z
---
# S-1145 flai/cmd's parallel tests share slog's default logger, so a warning one test logs is written to another test's buffer and the race tier fails now and then

## Goal

This story remediates [I-0634](../../../design/issues/I-0634-flai-cmd-s-parallel-tests-share-slog-s-default-logger-so-a-warning-one-test.md), "flai/cmd's parallel tests share slog's default logger, so a warning one test logs is written to another test's buffer and the race tier fails now and then". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0634 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0634 is closed with `flai issue close I-0634 --reason` saying what fixed it

## Tasks
- T-4952 Only the flai process sets slog's default logger, so a command a test runs leaves it alone, and tests hold both
- T-4953 The race tier passes on the fix, and I-0634 is closed saying what fixed it

## Notes

Cost of delay inputs set by flai from I-0634. time_lost_per_cycle 20m: 20m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2027-01-01T14:50:55Z, 0.8 days before this story; under one cycle counts as one).

### Planning

**The solution proposed:** only the flai process sets slog's default logger. `Execute` marks the app it makes, and `initLogger` in `flai/cmd/root.go` calls `slog.SetDefault` for that app alone. A command a test runs then leaves the default logger as it was, so no test's buffer is ever behind it. What flai logs for the operator does not change.

I-0634 names a second way: give `workitem` the logger of the command that opens the repository. It is not taken. `config`, `itemedit`, `hostapi`, and `mergequeue` log through the default too, so each would stay a source of the same race until it was given a logger as well.

**Touches,** each a file:

- `flai/cmd/root.go`: design. I-0634 names it, and it holds the only `slog.SetDefault` outside the tests.
- `flai/cmd/root_test.go`: layout. It is new, for the tests of `root.go`, which has no test file of its own.
- `design/issues/I-0634-flai-cmd-s-parallel-tests-share-slog-s-default-logger-so-a-warning-one-test.md` and `design/issues/summary.md`: design. Criterion 2 closes the issue, and `flai issue close` writes both.

The story declared no touches. Co-change adds none: the files it lists most, such as `docs/users/flai-reference.md` at 28%, change when a command or a flag does, and this story changes neither. The packages that log through the default stay as they are.

**Forecast:** 15m, adjusted from flai's 7m. flai's figure is the median of four small stories times this one's size. This story also runs the race detector before and after the fix, and then the whole race tier, which took 304 s on this host when `design/system/workflow.md` recorded it. S-1133 and S-1110, which also fixed tests of flai, took 11m and 22m of agent time. The delivery is flai's, 2027-01-04T03:19:00Z, moved by the 8m added.

**Cost of delay:** 50 USD a week, flai's own figure from the input it set: 20m a week at 150 USD an hour. It stands. I-0634 has one occurrence, and the race tier runs only by name, so nothing supports a higher count.

**After:** none. The story reads no other story's output.
- 2027-01-02T09:55:08Z: moved to validate: approved by orchestrator at 2027-01-02T09:53:42Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: b37ad6134b3682619285333f6a0c71d935f85f6a
- Lane: S-1145-20270102T095509Z
- Enqueued verified: b8f428edc55363e30c8f43d5e4462dc88ff082bd
- At: 2027-01-02T10:06:34Z

Verdict: pass. Both criteria are met at b8f428edc, every changed file is within the story's touches, and the close-out passed there.

- 1: flai/cmd/root.go, flai/cmd/root_test.go
- 2: design/issues/I-0634-flai-cmd-s-parallel-tests-share-slog-s-default-logger-so-a-warning-one-test.md, design/issues/summary.md
