---
id: ADR-0344
title: "flai stream sync and flai task done refuse while another close-out, rebase and resolve, or state job of the story runs, and every process a job starts carries its id in FLAI_JOB"
status: accepted
date: 2026-12-08
supersedes: []
superseded_by: []
---

# ADR-0344 flai stream sync and flai task done refuse while another close-out, rebase and resolve, or state job of the story runs, and every process a job starts carries its id in FLAI_JOB

## Context

flai serve runs a story's close-out, rebase and resolve, and state jobs in the story's worktree. Each runs test tiers over the worktree's files, sometimes for over ten minutes. [ADR-0313](0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md) keeps one job per story, so a close-out asked for while a job of the story runs gets that job back and starts nothing. Nothing stopped the story's agent from running `flai stream sync` in the same worktree meanwhile. [I-0424](../issues/I-0424-flai-stream-sync-rebases-a-story-s-branch-under-its-own-running-close-out-job.md) records the case: S-0813's agent synced after an `overlapped` change while its close-out ran. The rebase brought main's files in mid-run, the integration tier failed after 11m42s on symbols the tiers had not been built against, and the run was lost. The operator chose the fix on TH-1386.

## Decision

A sync of a story's branch refuses, changing nothing, while a job of flai serve's other than its own runs in the story's worktree.

1. `storygit.Sync`, behind `flai stream sync` and `flai task done`'s sync step, refuses before any git call while a job of the story runs: a close-out, a rebase and resolve, or a state job. It reads the story's job files under `.flai-cache/verify/jobs/` (`closeout.RunningJob`). The refusal names the job, its kind, and its log. It says to wait for the job's `verified` event, or for it to end, then sync again and ask for the close-out again. `flai task done` checks the same before its commit step, so it stops at `commit` before it commits anything (`storygit.JobRefusal`).
2. Every process a job starts carries the job's id in `FLAI_JOB` (`closeout.JobEnv`). flai serve sets it where it builds the job's environment, on the host and in a story's container, dropping one it inherited. A sync whose `FLAI_JOB` names the running job is the job's own and runs. Such syncs are the close-out script's `flai stream sync` ([ADR-0310](0310-a-close-out-whose-first-flai-verify-stops-at-sync-syncs-and-verifies-again.md)) and the rebase step of the resolve and state jobs.
3. A job file records the PID and start time of the flai serve that runs it (`serve_pid`, `serve_start`). A job whose flai serve no longer runs, by that PID and start time, refuses nothing. So a job a dead flai serve left `running` blocks no sync before the next flai serve ends it `interrupted`. A job file written before this change names no flai serve, and refuses until that sweep. The process checks move from `flai/internal/serve` to a package of their own, `flai/internal/proc`, so that storygit can reach them.

## Consequences

- A story's agent that gets the refusal waits for the job's `verified` event, which it holds `wait_for_events` for anyway, before it syncs.
- An `overlapped` change during a close-out is answered after the close-out ends: the close-out's own last check syncs and verifies again when main moved ([ADR-0156](0156-a-close-out-that-main-outran-syncs-and-verifies-again-at-most-three-rounds-and.md)).
- `flai accept` and the merge queue rebase through `storygit.Rebase`, not `Sync`, and are not refused. An acceptance of a story in review is the operator's or the orchestrator's, and ADR-0325 stops a running rebase and resolve job when its story leaves review.

## Alternatives considered

- Refuse only in `flai stream sync`'s command and in `flai task done`: smaller, but any other caller of `storygit.Sync` stays open to the same race.
- Let the close-out notice that its head moved and stop early: it loses less time, but the run is still lost, and the agent is not told why.
