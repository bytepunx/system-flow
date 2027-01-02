---
id: S-1152
type: story
nature: remediation
title: TestAskAsksForAChecksRun fails on a loaded host, since flai serve's stand-in has 50ms to take the request
status: done
owner: alex
created: 2027-01-02T08:59:10Z
updated: 2027-01-02T11:38:48Z
transitions:
  - to: ready
    at: 2027-01-02T10:59:47Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-02T11:13:25Z
    by: agent-S-1152
  - to: review
    at: 2027-01-02T11:20:07Z
    by: agent-S-1152
  - to: validate
    at: 2027-01-02T11:31:27Z
    by: flai
  - to: done
    at: 2027-01-02T11:38:48Z
    by: orchestrator
tags: []
topics: [testing]
touches: [flai/internal/kluster/request_test.go, flai/internal/closeout/closeout_test.go, design/issues/I-0632-testaskasksforachecksrun-fails-on-a-loaded-host-since-flai-serve-s-stand-in-has.md, design/issues/summary.md]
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
  seconds: 409
  priced_by: harness
  turns:
    - day: 2027-01-02
      ceremony: 1
      test_runs: 3
      hand_edits: 1
      work: 11
  subagents:
    - type: verifier
      runs: 1
      calls: 5
      cost: 0.3069
      last: 2027-01-02T11:19:12Z
  models:
    - model: claude-opus-5-6
      input: 40
      output: 14352
      cache_read: 4209503
      cache_write: 336477
      cost: 3.8209
    - model: claude-sonnet-5-6
      input: 12
      output: 5750
      cache_read: 235416
      cache_write: 90350
      cost: 0.3069
  strategic:
    - kind: planner
      seconds: 95
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 22
          output: 12120
          cache_read: 1904271
          cache_write: 195402
          cost: 2.1866
    - kind: orchestrator
      seconds: 97
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 21
          output: 121
          cache_read: 960529
          cache_write: 249079
          cost: 1.5307
cost_of_delay:
  inputs:
    time_lost_per_cycle: 12m
    by: flai
    at: 2027-01-02T08:59:10Z
  value: 30
  by: planner-S-1152
  at: 2027-01-02T10:54:43Z
forecast:
  duration: 20m
  delivery: 2027-01-02T12:11:00Z
  basis: "Its own forecast of 20m; 1st in the pull order with an in-progress limit of 2, behind S-1115 and S-1240."
  by: flai
  at: 2027-01-02T11:01:45Z
finalized:
  by: orchestrator
  at: 2027-01-02T10:58:59Z
evidence:
  - criterion: The cause I-0632 describes no longer occurs, with a test that reproduces it where one fits
    commit: 6d289e0a8a03d28a8968cb174892494bf49f1783
    files: [flai/internal/kluster/request_test.go, flai/internal/closeout/closeout_test.go]
    test: "TestAskIsAnsweredByAFlaiServeThatLooksLate in both packages, seen to fail with the 50ms wait; go test -race -count=20 of both at a load average of about 20"
    by: agent-S-1152
    at: 2027-01-02T11:20:02Z
  - criterion: "I-0632 is closed with `flai issue close I-0632 --reason` saying what fixed it"
    commit: 6d289e0a8a03d28a8968cb174892494bf49f1783
    files: [design/issues/I-0632-testaskasksforachecksrun-fails-on-a-loaded-host-since-flai-serve-s-stand-in-has.md, design/issues/summary.md]
    test: "I-0632 reads status closed with the reason, and summary.md no longer lists it; flai check --strict in the close-out"
    by: agent-S-1152
    at: 2027-01-02T11:20:02Z
---
# S-1152 TestAskAsksForAChecksRun fails on a loaded host, since flai serve's stand-in has 50ms to take the request

## Goal

This story remediates [I-0632](../../../design/issues/I-0632-testaskasksforachecksrun-fails-on-a-loaded-host-since-flai-serve-s-stand-in-has.md), "TestAskAsksForAChecksRun fails on a loaded host, since flai serve's stand-in has 50ms to take the request". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0632 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0632 is closed with `flai issue close I-0632 --reason` saying what fixed it

## Tasks
- T-4993 The kluster and close-out request tests that expect an answer give flai serve's stand-in 30 seconds to take the request, and the stand-in ends with its test
- T-4994 I-0632 is closed with what ended it

## Notes

Cost of delay inputs set by flai from I-0632. time_lost_per_cycle 12m: 12m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2027-01-01T12:34:08Z, 0.9 days before this story; under one cycle counts as one).

### Planning

**Cause, read in the code.** The test asks for a checks run with `quick`, a wait that withdraws the request when nobody takes it within 50ms. A goroutine in the test stands in for flai serve and takes it. On a loaded host that goroutine may not run for longer than 50ms, and the test then fails as if flai serve were not running. Only the tests have this fault: in use, `Ask` gives flai serve 10 seconds.

The same wait serves two kinds of test. Those where nobody takes the request need it short. Those that expect an answer need it long.

**Solution.** The issue's instance suggests it: a longer wait for the tests that expect an answer, 30 seconds as `shortWait` in `flai/internal/serve/forgemerge_test.go` has. A test still ends as soon as the answer is there. A stand-in that starts looking only after 200ms reproduces the fault every time, on any host.

Two parts go beyond the one test the issue names:

- **Every test with the fault, in both packages.** Seven tests of `flai/internal/kluster` share the wait. `flai/internal/closeout` has a copy of it and of the stand-in, and two tests there have the same fault.
- **The stand-in's own end.** It gives up after five seconds, so a longer wait alone would leave a limit that a loaded host can pass. It can also outlive its test and panic the test binary, which [D-0844](../../../design/digest/D-0844-a-flai-go-test-s-helper-goroutine-that-writes-files-or-reports-with-t-errorf-is.md) records for the same kind of helper in two other packages.

**Left as they are.** The other 50ms waits for flai serve, in `flai/cmd`, `flai/internal/mcpserver`, and `flai/internal/serve`, are in tests where nobody takes the request, save one in `forgemerge_test.go` that is meant to run out on the answer. The helpers in `flai/cmd` and `flai/internal/mcpserver` that expect an answer wait 3 seconds or more, and no failure of theirs is recorded for it.

**Touches.** The story declared none.

- Goal: `flai/internal/kluster/request_test.go`, the issue's file, and `design/issues/summary.md`, which closing the issue rewrites.
- Layout, from a search for the same wait: `flai/internal/closeout/closeout_test.go`.
- Co-change, from `flai touches suggest` on the two test files, lists the code they test and its callers. All are left out, since no product code changes.

**Forecast.** flai gives 15m. It is raised to 20m, since S-1110, S-1112, and S-1146, which fixed like faults in tests, took 22, 12, and 27 minutes of agent time. The delivery is flai's, 5 minutes later.

**Cost of delay.** flai's 30 USD a week stands: 12 minutes lost per weekly cycle at 150 USD an hour. It rests on one occurrence, counted over less than a day.
- 2027-01-02T11:31:27Z: moved to validate: approved by orchestrator at 2027-01-02T11:27:08Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 467ed941bd7904809b15c17d97e8d176879b2d6b
- Lane: S-1152-20270102T113128Z
- Enqueued verified: 6d289e0a8a03d28a8968cb174892494bf49f1783
- At: 2027-01-02T11:38:48Z

Verdict: both criteria are met at 6d289e0a8a03d28a8968cb174892494bf49f1783, and nothing found stands against acceptance. The runs under load rest on the story's own record, not on a run by the verifier.

- 1: flai/internal/kluster/request_test.go, flai/internal/closeout/closeout_test.go
- 2: design/issues/I-0632-testaskasksforachecksrun-fails-on-a-loaded-host-since-flai-serve-s-stand-in-has.md, design/issues/summary.md
