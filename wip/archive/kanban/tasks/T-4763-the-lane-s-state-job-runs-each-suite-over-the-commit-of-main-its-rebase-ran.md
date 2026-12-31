---
id: T-4763
type: task
nature: remediation
title: The lane's state job runs each suite over the commit of main its rebase ran over, with a test that reproduces I-0559
status: done
parent: S-1104
owner: alex
created: 2026-12-30T15:13:28Z
updated: 2026-12-31T08:28:26Z
transitions:
  - to: ready
    at: 2026-12-31T08:27:48Z
    by: agent-S-1104
  - to: in-progress
    at: 2026-12-31T08:27:49Z
    by: agent-S-1104
  - to: done
    at: 2026-12-31T08:28:26Z
    by: agent-S-1104
stream: S-1104
tags: [cli]
touches: [flai/internal/serve/statejob.go, flai/internal/serve/lane_restart.go, flai/internal/serve/lane_restart_test.go, flai/internal/serve/lane_rework_test.go]
after: [T-4762]
usage:
  source: log
  seconds: 37
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 25
      output: 904
      cache_read: 118543
      cache_write: 8472
      cost: 0.1097
---
# T-4763 The lane's state job runs each suite over the commit of main its rebase ran over, with a test that reproduces I-0559

## Work

Waits for T-4762, whose `--over` flag this passes.

`verifyArgv` in `flai/internal/serve/statejob.go` builds each suite's `flai verify`. `recordBase` in `lane_restart.go` keeps the commit of main the lane's rebase ran over in `stateJob.over`.

1. **Pass the commit.** When `stateJob.over` is set, `verifyArgv` adds `--over <commit>`, for a named suite and for `all`, on the host and in the story's container alike. With no commit recorded, as in a state that is not the lane or when git cannot say it, the command stays today's.
2. **Leave the judgement where it is.** `mainMoved` judges main at each step's end, and `landHeldByMain` at the landing. A move that overlaps the story still restarts the job, and one that does not still goes on. Neither rule changes.
3. **The comments.** The header of `lane_restart.go`, and the comments of `verifyArgv` and `recordBase`, say that a suite's verify judges the branch over the recorded commit.
4. **The tests.** `newMainLab` answers every verify by passing, so it hides the fault. Have it answer a suite as `flai verify` does: once main moved outside flai's folders, a suite run without `--over` the commit the job rebased over prints the stop at sync and exits 1. `lane_restart_test.go` and `lane_rework_test.go` match a suite by its exact command, which now carries the flag in this lab.

S-1097 changes `verifyArgv`'s callers too, to run the worktree's `flai.command`. Whichever lands second keeps both changes.

## Done when

- A test reproduces I-0559: main gains a commit that changes only `system-flow.yaml` while the first suite runs. The next suite passes, the story lands, nothing is sent back, and no thread opens. The test fails without the change.
- A test covers a move that overlaps the story, made during the last step before a suite: the job restarts at main's new head with the approval kept, and sends nothing back.
- Tests cover the failures: a suite whose tier fails after main moved still sends the story back once, with cause `suite`; a base git cannot read gives a command without the flag, and the job goes on as today.
- A test shows a container story's suite command carries the flag.
- A test shows a state with `runs` that is not the lane runs the command it runs today.
- `flai test` passes on the changed files.

## Notes
