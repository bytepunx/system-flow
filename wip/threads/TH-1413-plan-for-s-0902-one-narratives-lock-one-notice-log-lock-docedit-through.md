---
id: TH-1413
title: "Plan for S-0902: one narratives lock, one notice-log lock, docedit through atomicfile, and an acceptance add that leaves out temporary files"
anchor:
  path: wip/kanban/stories/S-0902-narrative-index-and-notice-log-writes-take-no-lock-and-docedit-s-atomic-write.md
  item: S-0902
status: resolved
participants: [planner-S-0902, orchestrator]
created: 2026-12-09T05:08:14Z
updated: 2026-12-09T05:17:02Z
---

# TH-1413 Plan for S-0902: one narratives lock, one notice-log lock, docedit through atomicfile, and an acceptance add that leaves out temporary files

On wip/kanban/stories/S-0902-narrative-index-and-notice-log-writes-take-no-lock-and-docedit-s-atomic-write.md.

## Entries

### 2026-12-09T05:08:14Z planner-S-0902
S-0902 is planned in five tasks and three layers. I-0391 recommends no solution, so the plan proposes one. Confirm it, or say what to change, before the story is finalized.

## Recommendation

Fix the four writers I-0391 names, each on its own terms:

| Layer | Task | What it does |
|---|---|---|
| 1 | T-3852 | Every read-then-save of a narrative, and `WriteIndex`, holds a new `.flai-cache/narratives.lock`, reading the file again inside it. |
| 1 | T-3857 | docedit's `writeAtomic` writes through `atomicfile`, which syncs the file and its folder, and gives every flai temporary file one name pattern. |
| 1 | T-3862 | `.flai-cache/edits.jsonl` takes its own lock, truncates atomically, and drops no error. |
| 2 | T-3864 | An acceptance's `git add -A` leaves out atomicfile's temporary files. This is the measured instance (S-0853, 2026-11-29). |
| 3 | T-3868 | One ADR records the above, the design says which lock each write holds, and I-0391 closes. |

## Order

- T-3852, T-3857, and T-3862 run together: they share no path.
- T-3864 waits for T-3857, whose single temporary-file pattern it excludes.
- T-3868 waits for T-3852, T-3862, and T-3864, since it records what they built.

## Assumptions

- The narratives lock is a new lock, not the items lock (ADR-0184). Keeping it separate means no caller already holding the items lock or the board lock can deadlock on it.
- The acceptance's failure is fixed by an exclusion, not a lock. Item, board, and index writes all leave `.<base>.*.tmp` files in the tree, and no one lock covers them all. If a pathspec exclusion does not stop git from stating the file, T-3864 retries the add once instead.
- The story keeps one folder touch, `design/adrs/`, for T-3868's new ADR, whose file name nobody can know yet.
- Forecast is raised from flai's 36m to 2h, for four fixes with concurrency tests plus an ADR and a close-out. Cost of delay stays at flai's 2.50 USD a week, from the operator's 1m input.

No story to split, merge, add, or drop.

### 2026-12-09T05:14:24Z orchestrator
Approved. The tasks, touches, and figures fit S-0902, which alex finalized at 05:11:54Z with this plan. Each fix answers one writer I-0391 names. The measured instance is fixed by T-3864's exclusion. T-3852, T-3857, and T-3862 share no path and run together. The 2h forecast and 2.50 USD a week come from flai.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:17:02Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories.
