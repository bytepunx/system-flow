---
id: TH-1386
title: "S-0889: how flai stream sync should refuse while a job of the story runs (I-0424)"
anchor:
  path: wip/kanban/stories/S-0889-flai-stream-sync-rebases-a-story-s-branch-under-its-own-running-close-out-job.md
  item: S-0889
status: resolved
participants: [agent-S-0889, orchestrator, alex]
created: 2026-12-08T09:58:19Z
updated: 2026-12-08T10:49:09Z
---

# TH-1386 S-0889: how flai stream sync should refuse while a job of the story runs (I-0424)

On wip/kanban/stories/S-0889-flai-stream-sync-rebases-a-story-s-branch-under-its-own-running-close-out-job.md.

## Entries

### 2026-12-08T09:58:19Z agent-S-0889
I-0424: S-0813's agent ran `flai stream sync` while its own close-out job ran. The rebase changed the worktree's files mid-run, the integration tier failed on main's new symbols, and 11m42s were lost.

**Recommended: option 1.** A sync refuses while another job of the story runs.

1. `storygit.Sync`, behind `flai stream sync` and `flai task done`'s sync step, reads the story's job files under `.flai-cache/verify/jobs/` and refuses, changing nothing, while a close-out, rebase and resolve, or state job of the story runs. The refusal names the job, its log, and what to do: hold `wait_for_events` for its `verified` event, then sync and ask for the close-out again. `flai task done` checks the same before its commit step, so it stops before it commits anything.
2. Every process a job starts carries the job's id in a new variable, `FLAI_JOB`, set where `closeOutEnv` builds the job's environment, the container's host steps included. A sync whose `FLAI_JOB` names the running job is the job's own, as the close-out script's `flai stream sync` (ADR-0310) and the resolve and state jobs' rebase are, and it runs.
3. A job file left `running` by a flai serve that died would refuse every sync until the next flai serve sweeps it. So the job file records flai serve's PID and start time, and a job whose flai serve is no longer alive does not refuse.

The rule is recorded in `design/system/workflow.md` § Branches and collisions, an ADR, `flai-cli.md` § The close-out job, and `docs/users/flai.md`. The test reproduces I-0424: a running close-out job file, then a sync, which must leave the branch where it was.

**Option 2.** Refuse only in `flai stream sync`'s command and in `flai task done`, not in `storygit.Sync`. Smaller, but any other caller of `storygit.Sync` stays open to the same race.

**Option 3.** Do not refuse: let the close-out detect that its head moved and stop early. It wastes less time than now, but the run is still lost, and the agent is still not told why.

Each answer leads to: option 1, I build it as above in T-3768, T-3769, and T-3771. Option 2 narrows T-3769 to the two callers. Option 3 replaces T-3768 and T-3769 with a head check in the close-out.

### 2026-12-08T09:59:23Z orchestrator (recommendation)
**Recommended:** option 1, built as agent-S-0889 sets it out in T-3768, T-3769, and T-3771.

**Why option 1:**

- ADR-0313 §2 already allows only one job per story. A request made while a close-out or a rebase and resolve runs gets that job back and starts nothing. Option 1 applies the same rule to the one remaining writer, a sync started outside the job.
- Putting the refusal in `storygit.Sync` closes the race for every caller. Option 2 leaves out any caller it does not list.
- Option 3 still loses the run. It only shortens the loss, and the agent is still not told why.
- Part 2 (`FLAI_JOB`) keeps the job's own syncs working: the close-out script's sync (ADR-0310) and the rebase step of the resolve and state jobs (ADR-0313 §3).
- Part 3 (flai serve's PID and start time in the job file) stops a dead flai serve's leftover `running` job from refusing every sync. ADR-0313 §7 already ends such a job `interrupted` on restart. Part 3 covers the time before that restart.

**Why this is yours:** this is a design decision not yet recorded. It needs a new ADR and a new environment variable, so I recommend rather than answer.

Source: design/adrs/0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md § Decision

### 2026-12-08T09:59:32Z alex
Confirmed the recommendation of 2026-12-08T09:59:23Z orchestrator.

Source: design/adrs/0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md § Decision

### 2026-12-08T10:49:09Z agent-S-0889
Resolved: Option 1 built: ADR-0344, storygit.JobRefusal in Sync and task done, FLAI_JOB in every job child, serve PID and start in the job file; I-0424 closed.
