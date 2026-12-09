---
id: S-0889
type: story
nature: remediation
title: flai stream sync rebases a story's branch under its own running close-out job, so the job runs its tiers over a tree that changes beneath it
status: done
owner: alex
created: 2026-12-08T08:46:49Z
updated: 2026-12-08T12:14:07Z
transitions:
  - to: ready
    at: 2026-12-08T09:02:41Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-08T09:56:44Z
    by: agent-S-0889
  - to: review
    at: 2026-12-08T12:12:54Z
    by: agent-S-0889
  - to: done
    at: 2026-12-08T12:14:07Z
    by: orchestrator
blocked:
  - from: 2026-12-08T09:58:36Z
    until: 2026-12-08T09:58:36Z
    reason: awaiting the operator on TH-1386
  - from: 2026-12-08T09:58:50Z
    until: 2026-12-08T09:59:32Z
    reason: awaiting the operator on TH-1386
tags: [flai, close-out]
topics: [cli]
touches: [design/system/workflow.md, flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/resolvejob.go, flai/internal/serve/statejob.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, flai/cmd/stream.go, flai/cmd/stream_sync_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, design/system/flai-cli.md, docs/users/flai.md, design/adrs/README.md, design/issues/I-0424-flai-stream-sync-rebases-a-story-s-branch-under-its-own-running-close-out-job.md, design/issues/summary.md, docs/users/flai-reference.md, flai/internal/proc/proc.go, flai/internal/proc/proc_linux.go, flai/internal/proc/proc_linux_test.go, flai/internal/proc/proc_other.go, flai/internal/proc/proc_test.go, flai/internal/proc/proc_unix.go, flai/internal/proc/proc_windows.go, flai/internal/serve/proc_linux.go, flai/internal/serve/proc_linux_test.go, flai/internal/serve/proc_other.go, flai/internal/serve/proc_unix.go, flai/internal/serve/proc_windows.go, design/adrs/0344-flai-stream-sync-and-flai-task-done-refuse-while-another-close-out-rebase-and.md, docs/operators/settings.md, flai/cmd/task_done.go, flai/internal/serve/resolvejob_test.go, design/adrs/0346-a-job-file-that-names-no-flai-serve-refuses-no-sync-for-the-older-flai-serve.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 7662
  priced_by: harness
  turns:
    - day: 2026-12-08
      ceremony: 8
      work: 179
  models:
    - model: claude-opus-5-5
      input: 3397
      output: 138637
      cache_read: 41997770
      cache_write: 1101975
      cost: 18.1562
  strategic:
    - kind: planner
      seconds: 3
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 2
          output: 20
          cache_read: 85026
          cache_write: 2586
          cost: 0.006
        - model: claude-opus-5-5
          input: 5
          output: 924
          cache_read: 358417
          cache_write: 7262
          cost: 0.1591
    - kind: orchestrator
      seconds: 160
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 60
          output: 469
          cache_read: 1957394
          cache_write: 377394
          cost: 0.7769
        - model: claude-sonnet-5-5
          input: 4
          output: 27
          cache_read: 13507
          cache_write: 30286
          cost: 0.0366
cost_of_delay:
  inputs:
    time_lost_per_cycle: 19m
    by: flai
    at: 2026-12-08T08:46:49Z
  value: 47.5
  by: planner-S-0889
  at: 2026-12-08T08:59:21Z
forecast:
  duration: 1h
  delivery: 2026-12-08T11:05:00Z
  basis: "Its own forecast of 1h; 1st in the pull order with an in-progress limit of 3, behind S-0888, S-0890 and S-0891."
  by: flai
  at: 2026-12-08T09:08:34Z
finalized:
  by: orchestrator
  at: 2026-12-08T09:02:20Z
---
# S-0889 flai stream sync rebases a story's branch under its own running close-out job, so the job runs its tiers over a tree that changes beneath it

## Goal

This story remediates [I-0424](../../../design/issues/I-0424-flai-stream-sync-rebases-a-story-s-branch-under-its-own-running-close-out-job.md), "flai stream sync rebases a story's branch under its own running close-out job, so the job runs its tiers over a tree that changes beneath it". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0424 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0424 is closed with `flai issue close I-0424 --reason` saying what fixed it

## Tasks
- T-3767 Propose the fix for I-0424 to the operator and record it in the workflow design
- T-3768 Mark every child of a close-out, resolve, or state job with its job id, and give closeout the reader a sync asks
- T-3769 flai stream sync and flai task done's sync refuse while another job of the story runs, with a test that reproduces I-0424
- T-3771 Record the sync refusal in an ADR, the CLI design, and the user guide
- T-3773 Close I-0424 with what fixed it
- T-3792 Fix the close-out's integration findings: a sync's own job is named by SyncOptions.Job, and settings.md names FLAI_JOB
- T-3793 A job file that names no flai serve refuses no sync, since the older flai serve that wrote it gives its processes no FLAI_JOB

## Notes

Cost of delay inputs set by flai from I-0424. time_lost_per_cycle 19m: 25m per occurrence × 1 occurrence ÷ 1.3 cycles of 168h (first reported 2026-11-29T00:07:39Z, 9.4 days before this story).

### Planning

Planned by planner-S-0889 on 2026-12-08. The story declared no touches, and `flai touches suggest S-0889` had nothing to start from, so every touch below is predicted.

Touches, and where each came from:

| Touch | Source | Why |
|-------|--------|-----|
| `design/system/workflow.md` | design | § Branches and collisions (ADR-0019) records the decided refusal; § What a state's `runs` starts (S-0810) states the close-out refusal it mirrors |
| `flai/internal/closeout/closeout.go`, `closeout_test.go` | layout | the job files under `.flai-cache/verify/jobs/` and `Running`, which any process reads; the job variable and the reader a sync calls |
| `flai/internal/serve/verifyjob.go`, `verifyjob_test.go` | layout | `closeOutEnv`, which builds every job child's environment, and `answer`, the state-job refusal |
| `flai/internal/serve/verifyjob_container.go`, `resolvejob.go`, `statejob.go` | layout | the callers of `closeOutEnv` that run the job's own `flai stream sync` |
| `flai/internal/storygit/sync.go`, `sync_test.go` | layout | `storygit.Sync`, behind both `flai stream sync` and `flai task done`'s sync; the test that reproduces I-0424 |
| `flai/cmd/stream.go`, `flai/cmd/stream_sync_test.go` | layout | `flai stream sync`'s command and its words |
| `flai/internal/taskdone/taskdone.go`, `taskdone_test.go` | layout | `flai task done`'s sync step, which the MCP tool `task_done` runs |
| `design/system/flai-cli.md`, `docs/users/flai.md` | design | § The close-out job, and the user guide's § Story branches and § The close-out job |
| `design/adrs/README.md` | design | the index `flai adr new` regenerates for the ADR T-3771 writes; the ADR's own file is named when it is written, and `flai task done` adds it |
| `design/issues/I-0424-flai-stream-sync-rebases-a-story-s-branch-under-its-own-running-close-out-job.md`, `design/issues/summary.md` | declared | the issue the second criterion closes, and the summary flai regenerates |

No folder touch is kept. `after` is empty: the story reads no other open story's output. S-0888 also changes the close-out (its slow tiers when main moves), but it neither writes what this story reads nor reads what it writes. A trial merge judges any overlap on `flai/internal/serve/verifyjob.go`.

Forecast: `flai forecast S-0889` gave 43m: 122 s per unit of size over 97 large remediation stories on claude-opus-5-5, times size 21 (2 criteria, 19 touches). Raised to 1h. T-3767 waits for the operator's answer and the agent resumes after it, and the close-out runs the integration tier over `flai/internal/serve`, whose job tests are slow (S-0886's close-out took 10m16s). Delivery is flai's 09:51Z plus the extra 17m and about 20 minutes for the answer.

Cost of delay: `flai cod S-0889` gave 47.50 USD a week, from the operator's input of 19m lost per 168h cycle at 150 USD an hour. It stands: the input comes from I-0424's one occurrence of 25 minutes, and nothing in the story suggests another rate.

Tasks, in four layers:

1. T-3767: propose the fix to the operator on a thread and record it in `design/system/workflow.md`.
2. T-3768, after T-3767: every child of a close-out, resolve, or state job carries its job id. `closeout` gains the reader a sync asks.
3. T-3769, after T-3768: `storygit.Sync` refuses while another job of the story runs, with the test that reproduces I-0424.
4. T-3771 and T-3773, both after T-3769, run together: the ADR, the CLI design, and the user guide; and the issue's close.

### Accepted by the orchestrator

- Verified: 85a8450d595903a4ad12ed6a120a3b43bd666ebb
- At: 2026-12-08T12:14:07Z

Verdict: pass at 85a8450d595903a4ad12ed6a120a3b43bd666ebb: a sync now refuses while another job of the story runs, a test reproduces the case, and I-0424 is closed with a reason.
- 1: flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/cmd/stream.go, flai/cmd/stream_sync_test.go, flai/cmd/task_done.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/resolvejob.go, flai/internal/serve/statejob.go, flai/internal/serve/verifyjob_test.go, flai/internal/proc/proc.go
- 2: design/issues/I-0424-flai-stream-sync-rebases-a-story-s-branch-under-its-own-running-close-out-job.md, design/issues/summary.md
