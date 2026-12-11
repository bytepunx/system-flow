---
id: S-0928
type: story
nature: remediation
title: "The flai Go tests fail in CI: a second-boundary race, macOS's /private/var, and a notice log lock that times out under contention"
status: done
owner: alex
created: 2026-12-11T01:02:11Z
updated: 2026-12-11T01:50:07Z
transitions:
  - to: ready
    at: 2026-12-11T01:02:18Z
    by: system-flow
  - to: in-progress
    at: 2026-12-11T01:02:22Z
    by: agent-S-0928
  - to: review
    at: 2026-12-11T01:48:16Z
    by: agent-S-0928
  - to: done
    at: 2026-12-11T01:50:07Z
    by: orchestrator
tags: [flai]
topics: [testing]
touches: [flai/internal/sendback/sendback_test.go, flai/internal/mcpserver/orchestrate_test.go, flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go, flai/cmd/verify.go, flai/cmd/verify_test.go, flai/internal/storygit/mounts_test.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2760
  priced_by: harness
  turns:
    - day: 2026-12-11
      ceremony: 1
      test_runs: 6
      work: 36
  models:
    - model: claude-opus-5-5
      input: 92
      output: 26600
      cache_read: 11988562
      cache_write: 327950
      cost: 5.5537
  strategic:
    - kind: orchestrator
      seconds: 134
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 20
          output: 141
          cache_read: 672414
          cache_write: 165154
          cost: 0.2875
        - model: claude-sonnet-5-5
          input: 6
          output: 44
          cache_read: 46767
          cache_write: 40431
          cost: 0.0737
---
# S-0928 The flai Go tests fail in CI: a second-boundary race, macOS's /private/var, and a notice log lock that times out under contention

## Goal

The Go tests pass in CI on `ubuntu-latest` with `-race` and on `macos-latest`, so the `flai` workflow is green on main and a release is not stopped by a test that fails now and then. The operator asked for this on 2026-12-11.

## Acceptance criteria

- [x] `TestEscalateAsksTheOperatorOnARepeatedSendBacksThread` passes whether or not the send back's entry and `Escalate`'s are written in the same second, with a case for each that does not depend on the wall clock
- [x] `TestReleasePublishMakesNoStoryTaskBranchOrWorktree` passes with `TMPDIR` set to a symlink to a folder, as on macOS, where git prints the resolved path
- [x] `TestConcurrentRecordsAcrossACutLoseNoneOfTheNewest` passes with `go test -race -count=5` and while other packages' tests run, because a write to a notice log holds its lock for less work, not because `lockWait` is longer or the test writes less
- [x] The guarantees of I-0391 still hold: no append is lost across a cut, the cut stays atomic, and a log still keeps between 500 and 1000 entries
- [x] No test is skipped, retried, or loosened to pass

## Tasks
- T-3942 Test both sides of the second boundary of a repeated send back's thread
- T-3943 Compare a publish's worktrees with the resolved temp path
- T-3944 Parse a notice log under its lock only when a cut is due
- T-3949 Pass the integration tests macOS's CI has not reached yet

## Notes

Evidence: GitHub Actions runs 48668871421 (`flai`) and 48668870500 (`release flai`), both at `5042c750b`.

- **The second boundary.** `flai/internal/sendback/sendback_test.go:539` wants `"\n\n"+RepeatLine` in the last entry, which holds only when two entries written in one second join. Across a second's boundary the entry stands alone and begins with `RepeatLine`. It failed 4 of 400 runs locally and stopped the release of 1.115.57.
- **macOS.** `flai/internal/mcpserver/orchestrate_test.go:559` looks for `"worktree "+pf.root`; git prints `/private/var/...` where `t.TempDir()` gives `/var/...`. Reproduce on Linux with `TMPDIR=<symlink to a folder>`.
- **The lock.** `appendKept` in `flai/internal/itemedit/notice.go` reads and parses up to 1000 lines under the lock on every append, and `filelock.Lock` polls every 10 ms with no queue, so with 16 writers under `-race` some wait out the 5 s `lockWait` and their notices are dropped. One way: count or estimate by the file's size first, and parse only when a cut may be due.

### Accepted by the orchestrator

- Verified: 4879231f7616f9bd96eadac8caef7165b12a9eb2
- At: 2026-12-11T01:50:07Z

Verdict: pass. The diff meets all five criteria at 4879231f7616; the close-out passed there, and the named tests of criteria 2 (TMPDIR a symlink) and 3 (go test -race -count=5) passed in the worktree. macOS itself shows only in CI after the push.

- 1: flai/internal/sendback/sendback_test.go
- 2: flai/internal/mcpserver/orchestrate_test.go
- 3: flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go
- 4: flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go
- 5: flai/internal/sendback/sendback_test.go, flai/internal/mcpserver/orchestrate_test.go, flai/internal/itemedit/notice_test.go, flai/internal/storygit/mounts_test.go, flai/cmd/verify_test.go
