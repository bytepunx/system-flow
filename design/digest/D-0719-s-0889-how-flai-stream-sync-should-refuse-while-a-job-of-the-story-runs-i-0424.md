---
id: D-0719
title: "S-0889: how flai stream sync should refuse while a job of the story runs (I-0424): Recommended: option 1, built as agent-S-0889 sets it out in T-3768, T-3769, and T-3771"
kind: answer
sources: [TH-1386]
topics: [cli, flai, go, code, all]
paths: [design/system/workflow.md, flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/resolvejob.go, flai/internal/serve/statejob.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, flai/cmd/stream.go, flai/cmd/stream_sync_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, design/system/flai-cli.md, docs/users/flai.md, design/adrs/README.md, design/issues/I-0424-flai-stream-sync-rebases-a-story-s-branch-under-its-own-running-close-out-job.md, design/issues/summary.md]
date: 2026-12-08
status: absorbed
absorbed_by: "design/adrs/0344-flai-stream-sync-and-flai-task-done-refuse-while-another-close-out-rebase-and.md#decision"
asked_again: []
cited: []
---

# D-0719 S-0889: how flai stream sync should refuse while a job of the story runs (I-0424): Recommended: option 1, built as agent-S-0889 sets it out in T-3768, T-3769, and T-3771

The operator, alex, answered TH-1386 at 2026-12-08T09:59:32Z.

What was asked:

```text
I-0424: S-0813's agent ran `flai stream sync` while its own close-out job ran. The rebase changed the worktree's files mid-run, the integration tier failed on main's new symbols, and 11m42s were lost.
```

The answer:

```text
**Recommended:** option 1, built as agent-S-0889 sets it out in T-3768, T-3769, and T-3771.

**Why option 1:**

- ADR-0313 §2 already allows only one job per story. A request made while a close-out or a rebase and resolve runs gets that job back and starts nothing. Option 1 applies the same rule to the one remaining writer, a sync started outside the job.
- Putting the refusal in `storygit.Sync` closes the race for every caller. Option 2 leaves out any caller it does not list.
- Option 3 still loses the run. It only shortens the loss, and the agent is still not told why.
- Part 2 (`FLAI_JOB`) keeps the job's own syncs working: the close-out script's sync (ADR-0310) and the rebase step of the resolve and state jobs (ADR-0313 §3).
- Part 3 (flai serve's PID and start time in the job file) stops a dead flai serve's leftover `running` job from refusing every sync. ADR-0313 §7 already ends such a job `interrupted` on restart. Part 3 covers the time before that restart.

**Why this is yours:** this is a design decision not yet recorded. It needs a new ADR and a new environment variable, so I recommend rather than answer.

Source: design/adrs/0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md § Decision
```

Source: TH-1386.
