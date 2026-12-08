---
id: T-3767
type: task
nature: remediation
title: Propose the fix for I-0424 to the operator and record it in the workflow design
status: done
parent: S-0889
owner: alex
created: 2026-12-08T08:58:09Z
updated: 2026-12-08T09:59:54Z
transitions:
  - to: ready
    at: 2026-12-08T09:58:10Z
    by: agent-S-0889
  - to: in-progress
    at: 2026-12-08T09:58:10Z
    by: agent-S-0889
  - to: done
    at: 2026-12-08T09:59:54Z
    by: agent-S-0889
stream: S-0889
tags: [close-out, design]
touches: [design/system/workflow.md]
usage:
  source: log
  seconds: 54
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 53
      output: 16442
      cache_read: 3850072
      cache_write: 157529
      cost: 2.0545
---
# T-3767 Propose the fix for I-0424 to the operator and record it in the workflow design

## Work

The story's goal asks for a fix proposed from I-0424's instances before any code is written. This task makes that proposal, asks the operator on a thread on S-0889, and records the answer in the design.

The cause, from the code:

- A close-out or rebase and resolve job that flai serve runs writes `S-nnnn.job.json` under `.flai-cache/verify/jobs/` (`closeout.Dir`), with no `Ended` while it runs. `closeout.Running` reads it from any process.
- flai serve refuses a close-out request while a state job of the story runs (`answer` in `flai/internal/serve/verifyjob.go`), from its own in-memory maps only.
- `storygit.Sync` (`flai/internal/storygit/sync.go`), behind `flai stream sync` (`flai/cmd/stream.go`) and `flai task done`'s sync step (`flai/internal/taskdone/taskdone.go`), reads no job. It rebases the worktree while the job's tiers run in it.
- The job itself runs `flai stream sync`: `scripts/close-out.sh`'s `sync_round`, the resolve and state jobs' rebase (`flai/internal/serve/resolvejob.go`), and the container close-out's host-side sync (`flai/internal/serve/verifyjob_container.go`). Its children get their environment from `closeOutEnv`, which names no job.

The fix to propose, recommended first:

1. `closeOutEnv` sets a new variable, such as `FLAI_CLOSEOUT_JOB=<job id>`, on every child of a close-out, resolve, or state job.
2. `storygit.Sync` refuses, rebasing nothing, while `closeout.Running` reports a job of the story whose id is not that variable's value. The refusal names the job, its kind, and when it started, and says to wait for the story's `verified` event, then sync. This covers `flai stream sync` and `flai task done` in one place, and the job's own sync still runs.
3. A job file left running by a flai serve that crashed reads as running until the next flai serve's sweep marks it interrupted. The refusal says so and names `flai verify S-nnnn --last`.

The alternative: refuse only in `flai stream sync`'s command, not in `storygit.Sync`, leaving `flai task done`'s sync free to rebase under a job.

Ask on a thread on S-0889 with `thread_open`. Wait for the answer. Then write what the operator decided into `design/system/workflow.md` § Branches and collisions (ADR-0019), beside the existing statement in § What a state's `runs` starts (S-0810) that a close-out is refused while a state job runs. Cite I-0424 and the thread.

## Done when

- The operator has answered the thread on S-0889 that proposes the fix.
- `design/system/workflow.md` § Branches and collisions (ADR-0019) describes the decided refusal and the job's own exemption.
- The narrative's `## Decisions` names the thread and the answer.

## Notes
