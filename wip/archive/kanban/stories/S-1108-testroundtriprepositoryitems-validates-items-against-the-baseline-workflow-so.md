---
id: S-1108
type: story
nature: remediation
title: TestRoundTripRepositoryItems validates items against the baseline workflow, so the first story accepted through the validating lane fails every close-out's integration tier
status: done
owner: alex
created: 2026-12-30T15:05:08Z
updated: 2027-01-01T00:30:38Z
transitions:
  - to: ready
    at: 2026-12-31T08:18:55Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-01T00:08:21Z
    by: agent-S-1108
  - to: review
    at: 2027-01-01T00:11:40Z
    by: agent-S-1108
  - to: validate
    at: 2027-01-01T00:22:59Z
    by: flai
  - to: done
    at: 2027-01-01T00:30:38Z
    by: alex
tags: [cli, tests]
topics: [testing]
touches: [flai/internal/workitem/workitem_test.go, design/issues/I-0504-testroundtriprepositoryitems-validates-items-against-the-baseline-workflow-so.md, design/issues/summary.md]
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
  seconds: 205
  priced_by: harness
  turns:
    - day: 2027-01-01
      ceremony: 1
      test_runs: 4
      work: 12
  subagents:
    - type: verifier
      runs: 1
      calls: 3
      cost: 0.1823
      last: 2027-01-01T00:11:03Z
  models:
    - model: claude-opus-5-6
      input: 38
      output: 8917
      cache_read: 3844361
      cache_write: 262838
      cost: 3.0501
    - model: claude-sonnet-5-6
      input: 8
      output: 3461
      cache_read: 110845
      cache_write: 54627
      cost: 0.1823
  strategic:
    - kind: planner
      seconds: 222
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 38
          output: 15817
          cache_read: 2634705
          cache_write: 251040
          cost: 2.8518
    - kind: orchestrator
      seconds: 301
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 41
          output: 325
          cache_read: 1831667
          cache_write: 304107
          cost: 2.7222
cost_of_delay:
  inputs:
    time_lost_per_cycle: 13m
    by: flai
    at: 2026-12-30T15:05:08Z
  value: 3.25
  by: planner-S-1108
  at: 2026-12-30T15:28:48Z
forecast:
  duration: 14m
  delivery: 2027-01-01T01:43:00Z
  basis: "Its own forecast of 14m; 2nd in the pull order with an in-progress limit of 2, behind S-1117 and S-1130."
  by: flai
  at: 2026-12-31T23:51:40Z
finalized:
  by: orchestrator
  at: 2026-12-30T15:36:40Z
evidence:
  - criterion: The cause I-0504 describes no longer occurs, with a test that reproduces it where one fits
    commit: fa1ce9e524b7864876ceec303dd3a78c2798514d
    files: [flai/internal/workitem/workitem_test.go]
    test: "TestRoundTripJudgesItemsByTheRepositorysOwnWorkflow passes, and fails with it.Validate() put back; TestRoundTripRepositoryItems passes without -short"
    by: agent-S-1108
    at: 2027-01-01T00:11:37Z
  - criterion: "I-0504 is closed with `flai issue close I-0504 --reason` saying what fixed it"
    commit: 751c460f09f6556d982a07b866017c2274bf9f41
    files: [design/issues/I-0504-testroundtriprepositoryitems-validates-items-against-the-baseline-workflow-so.md, design/issues/summary.md]
    test: "flai issue close I-0504 --reason --commit exited 0; the close-out's check and markdown steps passed"
    by: agent-S-1108
    at: 2027-01-01T00:11:37Z
---
# S-1108 TestRoundTripRepositoryItems validates items against the baseline workflow, so the first story accepted through the validating lane fails every close-out's integration tier

## Goal

This story remediates [I-0504](../../../design/issues/I-0504-testroundtriprepositoryitems-validates-items-against-the-baseline-workflow-so.md), "TestRoundTripRepositoryItems validates items against the baseline workflow, so the first story accepted through the validating lane fails every close-out's integration tier". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0504 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0504 is closed with `flai issue close I-0504 --reason` saying what fixed it

## Tasks
- T-4774 A short round-trip test holds that a repository's items are judged by its own workflow, reproducing I-0504
- T-4775 I-0504 is closed, naming S-1016's fix and the test that reproduces it

## Notes

Cost of delay inputs set by flai from I-0504. time_lost_per_cycle 13m: 20m per occurrence × 1 occurrence ÷ 1.5 cycles of 168h (first reported 2026-12-19T22:40:18Z, 10.7 days before this story).

### Planning

The cause is already fixed on main. S-1016's commit d8f9e497e, of 2026-12-19, made `roundTripProblems` judge each item with `ValidateIn` and the repository's own workflow. The issue stayed open. The planner read the code and did not run the test, as Go is not on its `PATH`; T-4774 runs it.

What the story still does: add a test that runs under `-short` and reproduces I-0504, and close the issue.

The story declared no touches. Where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/workitem/workitem_test.go` | Goal and layout: holds `TestRoundTripRepositoryItems` and `roundTripProblems` |
| The I-0504 file, `design/issues/summary.md` | Criterion 2: closing the issue writes both |

No touch is a folder. `flai/internal/workitem/item.go`, `rules.go`, and the documents co-change lists are left out, because no code outside the test file and no behaviour of flai changes.

- **Forecast, 14m:** flai's figure, unchanged. S-0361 and S-0499 also closed an issue that another story had fixed, and took 6m and 16m of agent time.
- **Cost of delay, 3.25 USD a week:** lowered from the 32.50 the inputs give. The 13m a cycle stopped being lost when the fix landed. What is left is an open issue that misleads its readers, and a guard that first runs in the validating lane. The value is a tenth of flai's figure, as S-0936's was in the same case. The inputs stay as they were set.
- **No `after`:** the story reads no other open story's output.
- 2027-01-01T00:22:59Z: moved to validate: approved by alex at 2027-01-01T00:22:07Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
