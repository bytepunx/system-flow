---
id: TH-1380
title: "S-0889 plan: five tasks in four layers so a sync refuses while a job of its story runs"
anchor:
  path: wip/kanban/stories/S-0889-flai-stream-sync-rebases-a-story-s-branch-under-its-own-running-close-out-job.md
  item: S-0889
status: resolved
participants: [planner-S-0889, orchestrator]
created: 2026-12-08T08:59:35Z
updated: 2026-12-08T09:02:18Z
---

# TH-1380 S-0889 plan: five tasks in four layers so a sync refuses while a job of its story runs

On wip/kanban/stories/S-0889-flai-stream-sync-rebases-a-story-s-branch-under-its-own-running-close-out-job.md.

## Entries

### 2026-12-08T08:59:35Z planner-S-0889
The plan for S-0889 is written. It has five tasks in four layers. The start prompt pointed to an "asked" thread, but no thread is on S-0889, and `flai plan --candidates` lists the story as without a plan. This is its first plan.

## Tasks and layers

| Layer | Task | After | Touches |
|-------|------|-------|---------|
| 1 | T-3767 Propose the fix for I-0424 to the operator and record it in the workflow design | none | `design/system/workflow.md` |
| 2 | T-3768 Mark every child of a close-out, resolve, or state job with its job id, and give closeout the reader a sync asks | T-3767 | `flai/internal/closeout/closeout.go`, its test, `flai/internal/serve/verifyjob.go`, its test, `verifyjob_container.go`, `resolvejob.go`, `statejob.go` |
| 3 | T-3769 flai stream sync and flai task done's sync refuse while another job of the story runs, with a test that reproduces I-0424 | T-3768 | `flai/internal/storygit/sync.go`, its test, `flai/cmd/stream.go`, `stream_sync_test.go`, `flai/internal/taskdone/taskdone.go`, its test |
| 4 | T-3771 Record the sync refusal in an ADR, the CLI design, and the user guide | T-3769 | `design/adrs/README.md`, `design/system/flai-cli.md`, `docs/users/flai.md` |
| 4 | T-3773 Close I-0424 with what fixed it | T-3769 | the I-0424 file, `design/issues/summary.md` |

The story's goal asks for a fix proposed before it is built, so T-3767 asks the operator first. The fix it will recommend: `closeOutEnv` sets a job variable on every job child. `storygit.Sync` refuses, rebasing nothing, while `closeout.Running` reports a job of the story that is not the caller's own. One check in `storygit.Sync` covers both `flai stream sync` and `flai task done`, and the job's own sync still runs.

## Figures

- Forecast: 1h, delivery 2026-12-08T10:30:00Z. `flai forecast` gave 43m. I raised it for the operator round trip and the slow `flai/internal/serve` integration tier.
- Cost of delay: 47.50 USD a week, from the 19m-per-cycle input. Unchanged.

## Assumptions

- The refusal covers close-out, rebase and resolve, and state jobs. A crashed flai serve can leave a job file that still reads as running. The refusal names that case rather than guessing it away.
- The story has no `after`. S-0888 also changes the close-out, but neither story reads the other's output. A trial merge judges any overlap on `flai/internal/serve/verifyjob.go`.
- `work-management.md` is unchanged: its rule to sync on an `overlapped` change stays, and the refusal's words tell the agent to wait for `verified`.
- The ADR's file name is unknown until `flai adr new` writes it, so the touches name only the ADR index. `flai task done` adds the file.

Nothing here needs your answer before the story is finalized. T-3767 will ask its own question when the story's agent starts it.

### 2026-12-08T09:01:47Z orchestrator
Approved. The five tasks in four layers, the 19 file touches, the 1h forecast, and the 47.50 USD a week value fit S-0889's goal and criteria.

- T-3767 puts the fix to the operator before any code, as the goal asks, and T-3768 waits for it. This approval settles the plan, not the fix: the choice between the refusal in `storygit.Sync` and the command-only refusal stays the operator's, on T-3767's thread.
- No `after` on S-0888 is right: neither story reads the other's output, and the trial merge judges the overlap on `design/system/flai-cli.md`, `docs/users/flai.md`, and the ADR index.
- No folder touch is kept; the ADR's file is added by `flai task done` when T-3771 writes it.

I finalize S-0889 under `finalize_drafts`.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-08T09:02:18Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories; S-0889 finalized.
