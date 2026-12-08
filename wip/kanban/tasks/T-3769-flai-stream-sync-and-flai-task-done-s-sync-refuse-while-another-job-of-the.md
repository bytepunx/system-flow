---
id: T-3769
type: task
nature: remediation
title: flai stream sync and flai task done's sync refuse while another job of the story runs, with a test that reproduces I-0424
status: done
parent: S-0889
owner: alex
created: 2026-12-08T08:58:26Z
updated: 2026-12-08T10:39:19Z
transitions:
  - to: ready
    at: 2026-12-08T10:13:19Z
    by: agent-S-0889
  - to: in-progress
    at: 2026-12-08T10:13:20Z
    by: agent-S-0889
  - to: done
    at: 2026-12-08T10:39:19Z
    by: agent-S-0889
stream: S-0889
tags: [close-out, sync]
touches: [flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, flai/cmd/stream.go, flai/cmd/stream_sync_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/internal/proc/proc.go, flai/internal/proc/proc_unix.go, flai/internal/proc/proc_linux.go, flai/internal/proc/proc_other.go, flai/internal/proc/proc_windows.go, flai/internal/proc/proc_test.go, flai/internal/proc/proc_linux_test.go, flai/internal/serve/proc_unix.go, flai/internal/serve/proc_linux.go, flai/internal/serve/proc_linux_test.go, flai/internal/serve/proc_other.go, flai/internal/serve/proc_windows.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, docs/users/flai-reference.md]
after: [T-3768]
usage:
  source: log
  seconds: 1559
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 82
      output: 25476
      cache_read: 5965575
      cache_write: 244087
      cost: 3.1835
---
# T-3769 flai stream sync and flai task done's sync refuse while another job of the story runs, with a test that reproduces I-0424

## Work

Build the sync side of the fix. It waits for T-3768 because it calls the reader and reads the variable that task adds.

- In `storygit.Sync` (`flai/internal/storygit/sync.go`), before any git command, call the reader with the story, the project's cache folder, and the value of the job variable in the environment. While it reports a job, return a stopped result, or an error, as the operator decided on T-3767's thread. Leave the branch and the worktree untouched. Name the job's id, its kind, and when it started. Say to wait for the story's `verified` event and sync then, and name `flai verify S-nnnn --last` for a job a crashed flai serve left running.
- Make `flai stream sync` (`flai/cmd/stream.go`) print that refusal and exit non-zero. Make `flai task done`'s sync step (`flai/internal/taskdone/taskdone.go`) stop on it with the same words, as it stops on any sync failure, so that the MCP tool `task_done` answers it too.
- Tests:
  - Reproduce I-0424 in `flai/internal/storygit/sync_test.go`: write a job file for the story with no `Ended`, move main ahead, run `Sync`, and check that it refuses and that the branch's head is unchanged.
  - With the variable set to that job's id, `Sync` rebases.
  - With the job ended, `Sync` rebases.
  - `flai/cmd/stream_sync_test.go` checks the command's words and exit.
  - `flai/internal/taskdone/taskdone_test.go` checks that the sync step stops on it.

## Done when

- `flai stream sync S-nnnn` and `flai task done` refuse while a close-out, resolve, or state job of the story runs and the caller is not that job, rebasing nothing.
- The job's own sync, in `scripts/close-out.sh` and the resolve and state jobs, still rebases.
- The test that reproduces I-0424 fails without the change and passes with it.
- `flai test` passes on the changed paths.

## Notes
