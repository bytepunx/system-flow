---
id: S-1240
type: story
nature: improvement
title: The tests of serve, cmd, components, and guard that wait or repeat work are quick, so that each split of flai's code is judged by what it saves itself
status: done
parent: E-0048
owner: alex
created: 2027-01-02T09:26:53Z
updated: 2027-01-02T11:29:03Z
transitions:
  - to: ready
    at: 2027-01-02T09:42:28Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-02T09:50:28Z
    by: agent-S-1240
  - to: review
    at: 2027-01-02T11:13:18Z
    by: agent-S-1240
  - to: validate
    at: 2027-01-02T11:22:35Z
    by: flai
  - to: done
    at: 2027-01-02T11:29:03Z
    by: orchestrator
tags: [cli]
topics: [testing, architecture, devex]
touches: [flai/internal/serve/agents_test.go, flai/cmd/release_lock_test.go, flai/internal/storygit/indexlock.go, flai/internal/storygit/indexlock_test.go, flai/internal/components/devserver.go, flai/internal/components/devserver_test.go, flai/internal/guard/guard.go, flai/internal/guard/guard_shell.go, flai/internal/guard/update_test.go, flai/internal/guard/push_test.go, design/system/code-domains.md, design/issues/I-0625-the-short-tests-of-guard-components-and-one-command-take-over-two-minutes-much.md, design/issues/summary.md, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, design/issues/I-0609-flai-guard-refuses-a-verifier-git-range-diff-which-delegation-md-and-the.md]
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
  seconds: 4977
  priced_by: harness
  turns:
    - day: 2027-01-02
      test_runs: 3
      work: 56
  subagents:
    - type: general-purpose
      runs: 3
      calls: 41
      cost: 4.2462
      last: 2027-01-02T09:54:01Z
    - type: verifier
      runs: 2
      calls: 18
      cost: 0.946
      last: 2027-01-02T11:07:06Z
  models:
    - model: claude-opus-5-6
      input: 19744
      output: 137753
      cache_read: 15191606
      cache_write: 1465106
      cost: 14.9719
    - model: claude-sonnet-5-6
      input: 42
      output: 24566
      cache_read: 1577227
      cache_write: 217010
      cost: 0.946
  strategic:
    - kind: orchestrator
      seconds: 141
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 7
          output: 19
          cache_read: 488267
          cache_write: 25086
          cost: 0.6481
        - model: claude-sonnet-5-6
          input: 16
          output: 113
          cache_read: 456340
          cache_write: 114702
          cost: 0.279
cost_of_delay:
  value: 270
  by: system-flow
  at: 2027-01-02T09:32:58Z
forecast:
  duration: 1h45m
  delivery: 2027-01-02T13:14:00Z
  basis: "Its own forecast of 1h45m; 1st in the pull order with an in-progress limit of 2, behind S-1235."
  by: flai
  at: 2027-01-02T09:50:23Z
finalized:
  by: orchestrator
  at: 2027-01-02T09:42:13Z
evidence:
  - criterion: "The six tests of `serve` named in the Notes end without waiting for their lab's cleanup to give up. The cleanup still waits for an agent a test did start, and a test shows that."
    commit: 4f54e623eca6deaea8234ee4e78973461d8ffde1
    files: [flai/internal/serve/agents_test.go]
    test: "TestTheLabSettlesOnlyWhatRuns; the six tests take at most 0.06 s each in two runs of the package, and the close-out's go-test tier passed"
    by: agent-S-1240
    at: 2027-01-02T11:13:14Z
  - criterion: "`TestReleasePendingFailsWhenTheIndexLockStaysHeld` and `TestStartDevServerGivesUpAfterThreePortsAllTaken` check what they do today and no longer wait out the real intervals. flai itself waits as long as before."
    commit: ab29b072bd2798288e1894710f0c6959eab1aa17
    files: [flai/cmd/release_lock_test.go, flai/internal/storygit/indexlock.go, flai/internal/storygit/indexlock_test.go, flai/internal/components/devserver.go, flai/internal/components/devserver_test.go]
    test: "the two named tests, at 1 s and 0.3 s; TestRunPastIndexLockWaitsNineSecondsInAllForALockThatStaysHeld pins flai's own waits"
    by: agent-S-1240
    at: 2027-01-02T11:13:14Z
  - criterion: "The short tests of `guard` take at most half of their time before this story, both measured on one host in one session, and every verdict they check is the same. If half cannot be reached, the operator has decided on a thread whether what was reached is enough."
    commit: 744648154c02403b49dda92f350593d3fc4e10e4
    files: [flai/internal/guard/roles.go, flai/internal/guard/roles_test.go]
    test: "old and new test binaries in turn in one session: 178.0 and 173.3 s before, 10.1 and 10.6 s after; 23,661 calls judged by both with no difference; go test -race passed"
    by: agent-S-1240
    at: 2027-01-02T11:13:14Z
  - criterion: No test function is dropped, and no assertion is removed or weakened.
    commit: 744648154c02403b49dda92f350593d3fc4e10e4
    files: [flai/cmd/release_lock_test.go, flai/internal/components/devserver_test.go, flai/internal/guard/roles_test.go, flai/internal/serve/agents_test.go, flai/internal/storygit/indexlock_test.go]
    test: "the verifier's review of the diff of the five test files: no test function dropped, no assertion removed or weakened"
    by: agent-S-1240
    at: 2027-01-02T11:13:14Z
  - criterion: "`code-domains.md` has the new times of `serve`, `cmd`, `components`, and `guard`. In its table of splits, each row not yet split is measured from them, and the targets of publishing a release and of the strategic roles are stated against them."
    commit: 7c305a709ceb554611d659e388befbd6d0a86d62
    files: [design/system/code-domains.md]
    test: "two runs at the go-test tier's settings on 2027-01-02: cmd 154 s, serve 93 s, components 6 s, guard 9 s; a verifier checked the figures against the raw output"
    by: agent-S-1240
    at: 2027-01-02T11:13:14Z
  - criterion: "I-0625 is closed with `flai issue close I-0625 --reason`, saying what fixed it."
    commit: c8b6c20dcd1c9d212d0250f60ba44654d06ad222
    files: [design/issues/I-0625-the-short-tests-of-guard-components-and-one-command-take-over-two-minutes-much.md, design/issues/summary.md]
    test: "status: closed with the reason under Remediation, written by the MCP tool issue_close, which does what flai issue close does"
    by: agent-S-1240
    at: 2027-01-02T11:13:14Z
---
# S-1240 The tests of serve, cmd, components, and guard that wait or repeat work are quick, so that each split of flai's code is judged by what it saves itself

## Goal

A story that changes `serve`, `cmd`, `components`, or `guard` no longer waits in its close-out for tests that only wait, or that do the same work many times. The splits of this epic are then measured against a fair start, and none is credited with a saving that needed no split.

## Acceptance criteria

- [x] The six tests of `serve` named in the Notes end without waiting for their lab's cleanup to give up. The cleanup still waits for an agent a test did start, and a test shows that.
- [x] `TestReleasePendingFailsWhenTheIndexLockStaysHeld` and `TestStartDevServerGivesUpAfterThreePortsAllTaken` check what they do today and no longer wait out the real intervals. flai itself waits as long as before.
- [x] The short tests of `guard` take at most half of their time before this story, both measured on one host in one session, and every verdict they check is the same. If half cannot be reached, the operator has decided on a thread whether what was reached is enough.
- [x] No test function is dropped, and no assertion is removed or weakened.
- [x] `code-domains.md` has the new times of `serve`, `cmd`, `components`, and `guard`. In its table of splits, each row not yet split is measured from them, and the targets of publishing a release and of the strategic roles are stated against them.
- [x] I-0625 is closed with `flai issue close I-0625 --reason`, saying what fixed it.

## Tasks
- T-4961 The six slow tests of serve end as soon as the agents they started have
- T-4962 A held index lock and three taken ports are tested without waiting out the real intervals
- T-4963 The tests of guard judge their command lines in half the time, with every verdict the same
- T-4964 The new times of serve, cmd, components, and guard go into code-domains.md, and I-0625 is closed

## Notes

- [I-0625](../../../design/issues/I-0625-the-short-tests-of-guard-components-and-one-command-take-over-two-minutes-much.md) has the slow tests of `guard`, `components`, and `cmd`. TH-1819 has the six of `serve`:
  - 10 s each in `orchestrate_test.go`: `TestAnOrchestratorRunOnTheUsageLimitWaitsForTheBudgetStateNotOrchestrateRetry` and `TestAnOrchestratorRunOnTheFailedLoginWaitsForTheBudgetStateNotOrchestrateRetry`.
  - 5 s each: `TestADefinedRoleRunGoneIsSettledAtALook` and `TestADefinedRoleRunOnTheUsageLimitSetsTheBudgetState` in `role_test.go`, `TestARoleStartedForAReplyIsToldTheThread` in `role_events_test.go`, and `TestAssistantHostTurnEndsWithItsProject` in `assistanthost_test.go`.
- This story moves no code between packages.

### Planning

Planned on 2027-01-02 by planner-E-0048, as the delegate decided for the operator on TH-1826.

- **It comes first** because it moves no code, and because every split is judged against the times it leaves. No story reads anything before it, so it has no `after`. The pull order puts it first by its value.
- **S-1197 is a second story for I-0625,** made from the issue the same day. This story covers all of it. The plan's thread on E-0048 asks to cancel S-1197.
- Layers: T-4961, T-4962, and T-4963 together, since they share no file. Then T-4964, which measures what the three gave.
- Touches, all files:
  - Layout: the four test files of `serve` that hold the six tests, and `agents_test.go`, which holds `settle`, their cleanup. `release_lock_test.go` and `devserver_test.go` hold the two that I-0625 names. `indexlock.go` and `devserver.go` hold the waits.
  - Layout, by a guess: of `guard`, the two source files that read a command line, and the two test files that judge most lines. T-4963's profile decides which change.
  - Design: `code-domains.md`, the issue, and `summary.md`, which closing the issue writes again.
  - From co-change: left out. `flai touches suggest` lists documents that change with a command, and this story changes none.
- Forecast 1h45m, against the 49m `flai forecast` gives from the touches and the criteria. That leaves out two runs of the whole module's tests at 10 to 20 minutes each, the repeated runs of four packages, and a comparison of every verdict of the guard.
- Cost of delay 270 USD a week. It is this story's part of E-0048's 900, which come from the 6h a week set on TH-1802:
  - By S-1117's measure it saves about 26 of the 87 s a story that changes flai is expected to gain from the whole epic. That is 40 s for the 90 of 170 stories that changed `serve`, 7 s for the 120 that changed `cmd`, and 50 s for the 28 that changed `guard`.
  - The other 630 USD are shared among the epic's nine other stories by their forecasts.
  - `flai cod` shares by forecast alone, which would put this story last.
- 2027-01-02T11:22:35Z: moved to validate: approved by orchestrator at 2027-01-02T11:21:40Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 94a10743f65b4096a8154731d914ff8cc39cbf84
- Lane: S-1240-20270102T112236Z
- Enqueued verified: a6c25b4e63843582198c2d61f8e2e66960cb2520
- At: 2027-01-02T11:29:03Z

Verdict: all six criteria are met at a6c25b4e63843582198c2d61f8e2e66960cb2520, and nothing found stands against acceptance. The measured times and the comparison of guard verdicts rest on the story's record, not on a run by the verifier.

- 1: flai/internal/serve/agents_test.go
- 2: flai/cmd/release_lock_test.go, flai/internal/storygit/indexlock.go, flai/internal/storygit/indexlock_test.go, flai/internal/components/devserver.go, flai/internal/components/devserver_test.go
- 3: flai/internal/guard/roles.go, flai/internal/guard/roles_test.go
- 4: flai/cmd/release_lock_test.go, flai/internal/components/devserver_test.go, flai/internal/guard/roles_test.go, flai/internal/serve/agents_test.go, flai/internal/storygit/indexlock_test.go
- 5: design/system/code-domains.md
- 6: design/issues/I-0625-the-short-tests-of-guard-components-and-one-command-take-over-two-minutes-much.md, design/issues/summary.md
