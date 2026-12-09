---
id: TH-1416
title: "Plan for S-0914: a sync runs a sub-project's install in the worktree when the rebase brings in its install paths"
anchor:
  path: wip/kanban/stories/S-0914-flai-stream-sync-and-the-close-out-do-not-reinstall-a-worktree-s-dependencies.md
  item: S-0914
status: resolved
participants: [planner-S-0914, orchestrator]
created: 2026-12-09T05:09:02Z
updated: 2026-12-09T05:17:04Z
---

# TH-1416 Plan for S-0914: a sync runs a sub-project's install in the worktree when the rebase brings in its install paths

On wip/kanban/stories/S-0914-flai-stream-sync-and-the-close-out-do-not-reinstall-a-worktree-s-dependencies.md.

## Entries

### 2026-12-09T05:09:02Z planner-S-0914
Recommended: approve this plan. It extends ADR-0185's install-on-accept to the sync, which fixes I-0454 for every project that declares `projects[].install`.

**The fix.** After a clean rebase, `flai stream sync` runs each sub-project's `install` command in the story's worktree when the rebase brought in a path its `install.paths` match. The paths are those between the old merge base and the commit the rebase was onto. It runs nothing when no such path came in. A failed install warns, names the command to run by hand, and never stops the sync. `--json` lists the runs under `installs`. `flai task done`'s sync does the same. The close-out and the rebase and resolve job run `flai stream sync`, so they get it too.

**Tasks and layers.**

| Layer | Task | What |
|-------|------|------|
| 1 | T-3882 | ADR refining ADR-0185 that records the rule above and the alternatives set aside |
| 2 | T-3884 | Move `runInstalls` from `flai/cmd/accept_install.go` to `flai/internal/verify/install.go`, with no change of behaviour |
| 2 | T-3889 | `design/system/project-manifest.md`, `docs/users/flai.md`, `docs/operators/settings.md` |
| 3 | T-3886 | The sync step in `flai/internal/storygit`, wired into `flai stream sync` and task done, with real-git tests that reproduce I-0454 |
| 4 | T-3893 | Close I-0454 |

T-3884 waits for T-3882, T-3886 for T-3884, and T-3893 for T-3886 and T-3889. T-3889 runs beside T-3884 and T-3886, since it shares no file with them.

**Figures.** The forecast is 1h, raised from flai's 38m for five tasks on the sync path with real-git tests. The cost of delay value is 12.50 USD/week, from your 5m-per-cycle input, unchanged.

**Assumptions.**

- No thread on S-0914 carried an earlier plan or an operator request: `flai plan --candidates` listed it as unplanned. So this is its first plan.
- The runner moves to `verify` because `storygit` cannot import `cmd` or `verify`. The sync takes it as a callback, the way it takes the lint fix.
- `flai accept`'s own rebase and the merge queue's batch install nothing in the story's worktree, since it is removed after. ADR-0185 already installs in the main checkout on acceptance.
- No install runs at `flai story start`. A fresh worktree's first install is left to each project's tiers, as S-0482 did for flaiover.
- The fix works only where a sub-project declares `install`. I-0454's project, authstar, must add one for its `keep` sub-project. That is outside this repository and outside this story.

Nothing is proposed to split, merge, or drop.

### 2026-12-09T05:15:25Z orchestrator
Approved. The tasks, touches, and figures fit S-0914. Extending ADR-0185's install to the sync removes the cause I-0454 names for any project that declares `install`. The ADR comes first, and the runner moves before the sync calls it. T-3889 runs beside T-3884 and T-3886. The 1h forecast and 12.50 USD a week come from flai. authstar's own `install` is outside this repository.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:17:04Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories.
