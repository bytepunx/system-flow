---
id: T-3768
type: task
nature: remediation
title: Mark every child of a close-out, resolve, or state job with its job id, and give closeout the reader a sync asks
status: done
parent: S-0889
owner: alex
created: 2026-12-08T08:58:17Z
updated: 2026-12-08T10:12:58Z
transitions:
  - to: ready
    at: 2026-12-08T10:00:14Z
    by: agent-S-0889
  - to: in-progress
    at: 2026-12-08T10:00:14Z
    by: agent-S-0889
  - to: done
    at: 2026-12-08T10:12:58Z
    by: agent-S-0889
stream: S-0889
tags: [close-out, serve]
touches: [flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/resolvejob.go, flai/internal/serve/statejob.go]
after: [T-3767]
usage:
  source: log
  seconds: 764
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 63
      output: 19727
      cache_read: 4619388
      cache_write: 189006
      cost: 2.4651
---
# T-3768 Mark every child of a close-out, resolve, or state job with its job id, and give closeout the reader a sync asks

## Work

Build the job side of the fix T-3767 records in `design/system/workflow.md`. It waits for T-3767 because the operator's answer there may change the variable or the job kinds the refusal covers.

- In `flai/internal/closeout/closeout.go`, export the variable's name (such as `JobEnv = "FLAI_CLOSEOUT_JOB"`) and a reader a sync calls, such as `SyncHeldBy(cacheDir, story, ownJob string) (Progress, bool, error)`. It reports the story's running job through `Running`, or `lastJob` for a state job, unless that job's id is `ownJob`.
- In `flai/internal/serve/verifyjob.go`, give `closeOutEnv` the job's id and append `JobEnv=<id>` to the environment it returns. Pass the id at every caller: the close-out in `verifyjob.go`, the container close-out's host-side sync in `verifyjob_container.go`, the rebase in `resolvejob.go`, and the state job's steps in `statejob.go`.
- Tests: `closeOutEnv` names the job, and drops a `JobEnv` it inherited (`verifyjob_test.go`). `SyncHeldBy` reports a job file with no `Ended`, and reports nothing for an ended job, for the job's own id, or for another story (`closeout_test.go`).

## Done when

- Every child process of a close-out, resolve, or state job runs with `JobEnv` set to that job's id, and an inherited value is replaced.
- `closeout.SyncHeldBy`, or the name chosen, reports a running job of the story other than the caller's own, with tests for each case above.
- `flai test` passes on the changed paths.

## Notes
