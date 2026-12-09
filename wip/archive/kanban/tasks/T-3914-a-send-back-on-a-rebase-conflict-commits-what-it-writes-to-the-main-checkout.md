---
id: T-3914
type: task
nature: remediation
title: A send-back on a rebase conflict commits what it writes to the main checkout before the story goes back to its agent
status: done
parent: S-0922
owner: alex
created: 2026-12-09T17:36:35Z
updated: 2026-12-09T21:15:45Z
transitions:
  - to: ready
    at: 2026-12-09T20:47:33Z
    by: agent-S-0922
  - to: in-progress
    at: 2026-12-09T20:47:33Z
    by: agent-S-0922
  - to: done
    at: 2026-12-09T21:15:45Z
    by: agent-S-0922
stream: S-0922
tags: [flai, accept, send-back]
touches: [flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/cmd/accept.go, flai/cmd/accept_conflict_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/mergequeue/batch.go, flai/internal/mergequeue/batch_test.go]
after: [T-3912]
usage:
  source: log
  seconds: 1692
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 741
      output: 63025
      cache_read: 10293708
      cache_write: 856643
      cost: 7.8513
---
# T-3914 A send-back on a rebase conflict commits what it writes to the main checkout before the story goes back to its agent

## Work

Settle criterion 2. It waits for T-3912, whose `accept_conflict_test.go` test it turns green.

- In `flai/internal/sendback/sendback.go`, add one helper that commits on the main branch, in the main checkout, only the paths a send-back wrote: the story file and the send-back thread file. Commit them by path, leaving every other uncommitted file as it is, with a subject such as `chore: [S-nnnn] send back to its agent`, and the main checkout's hooks.
- Call it from `sendBackUnsettled` in `flai/cmd/accept.go`, after the move and the thread, before it returns the error; from the rebase and resolve job's send-back on conflicts in `flai/internal/serve/resolvejob.go`; and from the merge queue's send-backs on a conflict with main in `flai/internal/mergequeue/batch.go` and `bisect.go`. A send-back for a failed check (`statejob.go`, `forgestatus.go`, `kluster.go`) is outside this criterion; leave it and say so in this task's Notes.
- A failed commit warns and does not undo the send-back.
- Remove T-3912's skip in `accept_conflict_test.go`, and add tests beside the job's and the queue's send-backs that the main checkout is clean of the story file after them.

## Done when

- After each send-back on a rebase conflict, `git status` in the main checkout no longer lists the story file or its thread, and other uncommitted files stay uncommitted.
- `flai test flai/internal/sendback flai/cmd flai/internal/serve flai/internal/mergequeue` passes.

## Notes
