---
id: S-1240
type: story
nature: improvement
title: The tests of serve, cmd, components, and guard that wait or repeat work are quick, so that each split of flai's code is judged by what it saves itself
status: in-progress
parent: E-0048
owner: alex
created: 2027-01-02T09:26:53Z
updated: 2027-01-02T11:12:26Z
transitions:
  - to: ready
    at: 2027-01-02T09:42:28Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-02T09:50:28Z
    by: agent-S-1240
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
  seconds: 4127
  estimated: true
  priced_by: estimate
  turns:
    - day: 2027-01-02
      test_runs: 2
      work: 40
  subagents:
    - type: general-purpose
      runs: 3
      calls: 41
      cost: 3.7351
      last: 2027-01-02T09:54:01Z
  models:
    - model: claude-opus-5-6
      input: 178
      output: 756
      cache_read: 10188427
      cache_write: 1382793
      cost: 9.5995
  strategic:
    - kind: orchestrator
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 1
          cache_read: 30142
          cache_write: 827
          cost: 0.0395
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
    commit: affd3060d647587b8ea05783ae1390034a2990a0
    files: [flai/internal/serve/agents_test.go]
    test: "TestTheLabSettlesOnlyWhatRuns; flai test of agents_test.go passed, and the six tests take at most 0.27 s each"
    by: agent-S-1240
    at: 2027-01-02T10:27:55Z
  - criterion: "`TestReleasePendingFailsWhenTheIndexLockStaysHeld` and `TestStartDevServerGivesUpAfterThreePortsAllTaken` check what they do today and no longer wait out the real intervals. flai itself waits as long as before."
    commit: 17e7fded90cef27e37a31f4b427bd975c5f03c66
    files: [flai/cmd/release_lock_test.go, flai/internal/storygit/indexlock.go, flai/internal/storygit/indexlock_test.go, flai/internal/components/devserver.go, flai/internal/components/devserver_test.go]
    test: "TestRunPastIndexLockWaitsNineSecondsInAllForALockThatStaysHeld and the two named tests; flai test of the five files passed"
    by: agent-S-1240
    at: 2027-01-02T10:27:55Z
  - criterion: "The short tests of `guard` take at most half of their time before this story, both measured on one host in one session, and every verdict they check is the same. If half cannot be reached, the operator has decided on a thread whether what was reached is enough."
    commit: 3d946172b9024ab01ee9a023b857770cc35181cb
    files: [flai/internal/guard/roles.go, flai/internal/guard/roles_test.go]
    test: "old and new test binaries in turn in one session: 178.0 and 173.3 s before, 10.1 and 10.6 s after; 23,661 calls judged by both with no difference"
    by: agent-S-1240
    at: 2027-01-02T10:27:55Z
  - criterion: No test function is dropped, and no assertion is removed or weakened.
    commit: 3d946172b9024ab01ee9a023b857770cc35181cb
    files: [flai/cmd/release_lock_test.go, flai/internal/components/devserver_test.go, flai/internal/guard/roles_test.go, flai/internal/serve/agents_test.go, flai/internal/storygit/indexlock_test.go]
    test: "git diff main of the five test files: no test function and no assertion is removed"
    by: agent-S-1240
    at: 2027-01-02T10:27:55Z
  - criterion: "`code-domains.md` has the new times of `serve`, `cmd`, `components`, and `guard`. In its table of splits, each row not yet split is measured from them, and the targets of publishing a release and of the strategic roles are stated against them."
    commit: d52ec3351136d07e02871e0d8725816dbc922524
    files: [design/system/code-domains.md]
    test: "two runs at the go-test tier's settings on 2027-01-02, the first by scripts/test-cost.sh --save: cmd 154 s, serve 93 s, components 6 s, guard 9 s; flai check --strict passed"
    by: agent-S-1240
    at: 2027-01-02T10:59:29Z
  - criterion: "I-0625 is closed with `flai issue close I-0625 --reason`, saying what fixed it."
    commit: d52ec3351136d07e02871e0d8725816dbc922524
    files: [design/issues/I-0625-the-short-tests-of-guard-components-and-one-command-take-over-two-minutes-much.md, design/issues/summary.md]
    test: "closed with the MCP tool issue_close, which does what flai issue close does; status: closed with the reason under Remediation"
    by: agent-S-1240
    at: 2027-01-02T10:59:29Z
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
