---
id: S-1235
type: story
nature: remediation
title: The preference tests pass only for a user named alex, so no flai release since 1.140.0 is published
status: done
owner: alex
created: 2027-01-02T09:05:33Z
updated: 2027-01-02T10:29:59Z
transitions:
  - to: ready
    at: 2027-01-02T09:19:45Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-02T09:41:45Z
    by: agent-S-1235
  - to: review
    at: 2027-01-02T10:15:25Z
    by: agent-S-1235
  - to: validate
    at: 2027-01-02T10:20:38Z
    by: flai
  - to: done
    at: 2027-01-02T10:29:59Z
    by: alex
tags: [cli, tests]
topics: [testing, release]
touches: [flai/cmd/preference_test.go, flai/internal/serve/assistant_test.go, flai/cmd/guard_roles_test.go, design/issues/I-0642-the-preference-tests-pass-only-for-a-user-named-alex-so-no-flai-release-since-1.md, design/issues/summary.md]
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
  seconds: 2028
  priced_by: harness
  turns:
    - day: 2027-01-02
      test_runs: 5
      work: 26
  subagents:
    - type: verifier
      runs: 1
      calls: 9
      cost: 0.3936
      last: 2027-01-02T10:01:02Z
  models:
    - model: claude-opus-5-6
      input: 66
      output: 19682
      cache_read: 8458505
      cache_write: 315497
      cost: 4.6096
    - model: claude-sonnet-5-6
      input: 20
      output: 7953
      cache_read: 600926
      cache_write: 101588
      cost: 0.3936
  strategic:
    - kind: orchestrator
      seconds: 179
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 30
          output: 151
          cache_read: 2487107
          cache_write: 296495
          cost: 3.5562
    - kind: delegate
      seconds: 51
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 14
          output: 64
          cache_read: 689687
          cache_write: 152544
          cost: 0.9425
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h
    by: orchestrator
    at: 2027-01-02T09:18:09Z
  value: 150
  by: planner-S-1235
  at: 2027-01-02T09:18:23Z
forecast:
  duration: 23m
  delivery: 2027-01-02T09:57:00Z
  basis: "Its own forecast of 23m; 1st in the pull order with an in-progress limit of 2, behind S-1145 and S-1146."
  by: flai
  at: 2027-01-02T09:26:10Z
finalized:
  by: orchestrator
  at: 2027-01-02T09:19:43Z
evidence:
  - criterion: The cause I-0642 describes no longer occurs, with a test that reproduces it where one fits
    commit: c051b24901b7daf298ec577fbb8306737df7c982
    files: [flai/cmd/preference_test.go, flai/internal/serve/assistant_test.go, flai/cmd/guard_roles_test.go]
    test: "TestPreferenceListsAddsAndStrikes fails as root before and passes after; TestARunningTurnIsFoundByItsCredential fails with a pause before the turn's record and passes after; TestGuardHoldsTheDelegateToTheMainCheckoutsFile fails with TMPDIR a symbolic link and passes after"
    by: agent-S-1235
    at: 2027-01-02T10:15:17Z
  - criterion: "I-0642 is closed with `flai issue close I-0642 --reason` saying what fixed it"
    commit: c051b24901b7daf298ec577fbb8306737df7c982
    files: [design/issues/I-0642-the-preference-tests-pass-only-for-a-user-named-alex-so-no-flai-release-since-1.md, design/issues/summary.md]
    test: I-0642 has status closed with its reason, and the close-out's flai check --strict passed
    by: agent-S-1235
    at: 2027-01-02T10:15:17Z
---
# S-1235 The preference tests pass only for a user named alex, so no flai release since 1.140.0 is published

## Goal

This story remediates [I-0642](../../../design/issues/I-0642-the-preference-tests-pass-only-for-a-user-named-alex-so-no-flai-release-since-1.md), "The preference tests pass only for a user named alex, so no flai release since 1.140.0 is published". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0642 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0642 is closed with `flai issue close I-0642 --reason` saying what fixed it

## Tasks
- T-4957 The preference test names the operator itself, so it passes whatever account runs it
- T-4958 The running turn's test waits until the conversation records its turn before it reads it
- T-4959 The delegate's guard test passes where the temporary folder is a symbolic link, as on macOS
- T-4960 The two changed packages pass in full, and I-0642 is closed saying what fixed it

## Notes

### Planning

The plan is summarised on TH-1861, where the orchestrator approved it. The scope is the decision on TH-1857: the two tests that stopped releases, and the macOS failure while its cause is small.

Proposed solution: each of the three tests stops depending on the machine that runs it. Only test files change.

Touches:

- `flai/cmd/preference_test.go`, `flai/internal/serve/assistant_test.go`, and `flai/cmd/guard_roles_test.go`: layout. Each holds one of the tests I-0642 names.
- The file of I-0642 and `design/issues/summary.md`: design, from the second criterion. Closing the issue writes both.
- Co-change added none. What `flai touches suggest` lists for the three tests, such as `flai/internal/guard/roles.go`, changed with them when features were built, and this story changes no such code.
- The story declared no touches, and keeps no folder touch.

Forecast: 23m is flai's own figure and stands. The edits are short, and most of the time goes to showing each failure first, the full tests of two large packages on one core, and the close-out. Delivery is flai's too, from the story's place in the pull order when it was planned, 117th. It comes forward when the story is finalized and promoted, and flai works it out again then.

Cost of delay: 150 USD a week is flai's own figure and stands. It comes from the input `time_lost_per_cycle: 1h`, set on TH-1861, at 150 USD an hour.

The story names none in `after`: it reads no other story's output.
- 2027-01-02T10:20:38Z: moved to validate: approved by alex at 2027-01-02T10:19:43Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
