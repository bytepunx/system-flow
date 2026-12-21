---
id: S-1024
type: story
nature: remediation
title: "Two flai tests that race on CI wait for what they check: the kluster Await test's write, and the held MCP start's journal entry"
status: done
owner: alex
created: 2026-12-20T22:00:31Z
updated: 2026-12-21T08:06:05Z
transitions:
  - to: ready
    at: 2026-12-20T22:07:41Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-20T22:07:47Z
    by: agent-S-1024
  - to: review
    at: 2026-12-21T07:47:55Z
    by: agent-S-1024
  - to: validating
    at: 2026-12-21T07:49:51Z
    by: flai
  - to: in-progress
    at: 2026-12-21T07:50:23Z
    by: flai
  - to: review
    at: 2026-12-21T08:04:53Z
    by: agent-S-1024
  - to: validating
    at: 2026-12-21T08:05:31Z
    by: flai
  - to: done
    at: 2026-12-21T08:06:05Z
    by: orchestrator
blocked:
  - from: 2026-12-20T23:02:17Z
    until: 2026-12-21T07:47:08Z
    reason: awaiting the operator on TH-1561
tags: [flai]
topics: [testing]
touches: [flai/internal/kluster/request_test.go, flai/internal/serve/mcpwait_test.go, design/issues/I-0508-testawaitwaitsforthejobtoend-fails-on-ci-when-the-test-ends-before-its.md, design/issues/I-0509-testastartwhosemcpservernevercomesfailspastthebound-reads-the-journal-before.md, design/issues/summary.md, design/issues/I-0511-issues-a-story-was-made-from-stay-uncommitted-in-the-main-checkout-so-issue.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4129
  priced_by: harness
  turns:
    - day: 2026-12-20
      ceremony: 1
      test_runs: 2
      hand_edits: 2
      work: 32
    - day: 2026-12-21
      ceremony: 1
      hand_edits: 1
      work: 46
  subagents:
    - type: general-purpose
      runs: 2
      calls: 37
      cost: 0.7658
      last: 2026-12-20T22:09:18Z
  models:
    - model: claude-opus-5-5
      input: 262
      output: 53191
      cache_read: 25432292
      cache_write: 844704
      cost: 12.2082
  strategic:
    - kind: planner
      seconds: 253
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 62
          output: 24381
          cache_read: 5522125
          cache_write: 233828
          cost: 3.4629
    - kind: orchestrator
      seconds: 317
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 83
          output: 629
          cache_read: 2948630
          cache_write: 509629
          cost: 1.2808
        - model: claude-sonnet-5-5
          input: 6
          output: 44
          cache_read: 49050
          cache_write: 42514
          cost: 0.0776
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: orchestrator
    at: 2026-12-20T22:03:36Z
  value: 25
  by: planner-S-1024
  at: 2026-12-20T22:05:25Z
forecast:
  duration: 40m
  delivery: 2026-12-20T22:53:00Z
  basis: "Its own forecast of 40m; 1st in the pull order with an in-progress limit of 2, behind S-1014."
  by: flai
  at: 2026-12-20T22:07:45Z
finalized:
  by: orchestrator
  at: 2026-12-20T22:07:15Z
waivers:
  - criterion: "Each failure is reproduced on main's test before its fix, and the fixed test passes the same stress run, with `GOMAXPROCS=1 go test -race -count=N -run <test>` beside a pinned CPU load, as D-0492 records. `flai/internal/serve` runs with `-skip '^TestGateway'`."
    reason: The failure is not reproduced after the patch even though it wasn't something we could observe in the test runs
    by: alex
    at: 2026-12-21T07:46:57Z
---
# S-1024 Two flai tests that race on CI wait for what they check: the kluster Await test's write, and the held MCP start's journal entry

## Goal

The push of e58208021 failed on GitHub in two places, each because of a test that races, not a fault in flai: the release flai verify job for flai/v1.135.1 (I-0508) and the flai workflow's ubuntu -race test job (I-0509). Each test waits for what it checks, so that neither fails on a slow or loaded runner.

- I-0508: `TestAwaitWaitsForTheJobToEnd` (`flai/internal/kluster/request_test.go`) returns while its goroutine is still inside `WriteAskedJob`. `atomicfile.WriteFile` renames the file and then syncs its folder. `Await` sees the ended job as soon as the rename lands, and the test returns. `t.TempDir`'s cleanup then removes the folder, so the goroutine's folder sync fails and reports through `t.Errorf`.
- I-0509: `TestAStartWhoseMCPServerNeverComesFailsPastTheBound` (`flai/internal/serve/mcpwait_test.go`) counts the journal's failed entries as soon as the run reads failed. `launcher.startFailed` records the run (`l.told`) before it journals it (`l.record`), so the count can be 0.

## Acceptance criteria

- [x] `TestAwaitWaitsForTheJobToEnd` waits for its goroutine to end, with a done channel or a WaitGroup, before it returns. No `t.Errorf` can then come during cleanup.
- [x] `TestAStartWhoseMCPServerNeverComesFailsPastTheBound` waits for the failed journal entry, or for the log line written after it, before it counts the entries, and it still asks for exactly one.
- [x] Each failure is reproduced on main's test before its fix, and the fixed test passes the same stress run, with `GOMAXPROCS=1 go test -race -count=N -run <test>` beside a pinned CPU load, as D-0492 records. `flai/internal/serve` runs with `-skip '^TestGateway'`.
- [x] I-0508 and I-0509 are closed, with what fixed them.
- [x] `flai test` passes.

## Tasks

- T-4348 TestAwaitWaitsForTheJobToEnd waits for the goroutine that ends the job before it returns
- T-4349 TestAStartWhoseMCPServerNeverComesFailsPastTheBound waits for the failed journal entry before it counts the entries
- T-4350 I-0508 and I-0509 are closed with what fixed them

## Notes

The failed runs are 50631999902 (release flai, tag flai/v1.135.1) and 50632000097 (flai, main). The other jobs passed on the same commit, including the whole suite on macOS. The production code is unchanged: in `startFailed`, writing the run before the journal is not a defect anyone else can see.

### Criterion 3

Criterion 3 is ticked on the operator's word on TH-1561, which accepts the overlay run below as I-0508's reproduction; the operator also recorded a waiver of it. I-0508 did not reproduce under the stress run the criterion names. Main's `TestAwaitWaitsForTheJobToEnd`, race-built with `GOMAXPROCS=1` and pinned to one CPU, failed 0 times at counts up to 2000, beside 8 or 40 busy loops, at `GOMAXPROCS` 1 and 4, on tmpfs and on ext4. It reproduced only with `go test -overlay` putting a 100 ms sleep between `atomicfile`'s rename and its folder sync: main's test then failed at once with I-0508's error, and the fixed test passed 5 of 5. The fixed test passed the stress run, at count 2000 beside 40 loops, with 0 failures. I-0509 meets the criterion: main's test failed 2 of 100 beside 40 loops, and the fixed test failed 0 of 100. The figures are in T-4348's and T-4349's Notes.

### Planning

Touches, file by file:

| Touch | From | Why |
|-------|------|-----|
| `flai/internal/kluster/request_test.go` | declared | holds `TestAwaitWaitsForTheJobToEnd` (T-4348) |
| `flai/internal/serve/mcpwait_test.go` | declared | holds `TestAStartWhoseMCPServerNeverComesFailsPastTheBound`; the `waitFor`, `entries`, and `logged` helpers it needs are in `agents_test.go` already (T-4349) |
| `design/issues/I-0508-…` | declared | closed by T-4350 |
| `design/issues/I-0509-…` | declared | closed by T-4350 |
| `design/issues/summary.md` | layout | `flai issue close` writes it again (T-4350) |

`flai touches suggest S-1024` listed only production and other test files that changed with these in 7 of 5225 commits: `flai/internal/kluster/request.go`, `flai/internal/serve/kluster_requests.go`, and the kluster command, MCP, and inbox files. None is kept: the story changes no production code, and `agents_start.go`'s `startFailed` stays as it is. No folder touch is kept. The story names no `after`: it reads no other story's output.

Forecast: `flai forecast` gave 26m, the median of 168 s per unit of size over 89 done remediation stories on claude-opus-5-5, times size 9 (5 criteria, 4 touches). Raised to 40m: each test needs two `-race` stress runs on one CPU under load, one on main's test and one on the fix, and D-0492 records loads that did not reproduce at first and needed S-0651's tighter one (S-0795). The delivery moves by the same 14m, to 2026-12-21T12:25:00Z, behind the 12 stories ahead in the pull order.

Cost of delay: 25 USD a week, as `flai cod S-1024` works it out from the orchestrator's input on TH-1559, `time_lost_per_cycle: 10m`: 10m lost per 168h cycle at 150 USD an hour, one cycle a week. It stands unadjusted: the races fire on some pushes, not every one, so one red run a week is a fair rate.

Tasks, in two layers:

1. T-4348 (kluster test) and T-4349 (serve test) run together: no `after` between them and no file in common.
2. T-4350 closes I-0508 and I-0509 after both, quoting each fix and its stress run's figures from their Notes.
- 2026-12-21T07:49:51Z: moved to validating: approved by orchestrator at 2026-12-21T07:49:13Z; flai serve pulled it into the validating lane validating, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-21T07:50:23Z: moved to in-progress: the rebase of story/S-1024 onto main stopped on conflicts in design/issues/I-0508-testawaitwaitsforthejobtoend-fails-on-ci-when-the-test-ends-before-its.md, design/issues/summary.md, which the acceptance of S-1024 by orchestrator cannot settle, so it aborted the rebase; its agent settles it in the worktree and syncs it with flai stream sync S-1024
- 2026-12-21T08:05:31Z: moved to validating: approved by orchestrator at 2026-12-21T07:49:13Z; flai serve pulled it into the validating lane validating, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 82a9ad09d8a53639b6b16d2b654998e16dd08d44
- Lane: S-1024-20261221T080532Z
- Enqueued verified: 8498e7aa2bf59b2cb2967bbc2b294b1429be4626
- At: 2026-12-21T08:06:05Z

Verdict: pass at 8498e7aa2bf59b2cb2967bbc2b294b1429be4626. The diff meets every criterion. Criterion 3 rests on the operator's word on TH-1561 and their waiver for I-0508, which was reproduced with an overlay rather than under load. The verifier did not rerun the stress runs; their figures are the story agent's.

- 1: flai/internal/kluster/request_test.go
- 2: flai/internal/serve/mcpwait_test.go
- 3: design/issues/I-0508-testawaitwaitsforthejobtoend-fails-on-ci-when-the-test-ends-before-its.md, design/issues/I-0509-testastartwhosemcpservernevercomesfailspastthebound-reads-the-journal-before.md
- 4: design/issues/I-0508-testawaitwaitsforthejobtoend-fails-on-ci-when-the-test-ends-before-its.md, design/issues/I-0509-testastartwhosemcpservernevercomesfailspastthebound-reads-the-journal-before.md, design/issues/summary.md
- 5: flai/internal/kluster/request_test.go, flai/internal/serve/mcpwait_test.go
