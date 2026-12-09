---
id: TH-1429
title: "Plan for S-0923: a waits-on record, a drain exception, a moved-head restart, a wait report, and a dry-run chain, in six tasks over four layers"
anchor:
  path: wip/kanban/stories/S-0923-a-pending-flai-upgrade-and-a-review-entry-close-out-job-wait-on-each-other-and.md
  item: S-0923
status: resolved
participants: [planner-S-0923, orchestrator]
created: 2026-12-09T18:13:16Z
updated: 2026-12-09T18:14:19Z
---

# TH-1429 Plan for S-0923: a waits-on record, a drain exception, a moved-head restart, a wait report, and a dry-run chain, in six tasks over four layers

On wip/kanban/stories/S-0923-a-pending-flai-upgrade-and-a-review-entry-close-out-job-wait-on-each-other-and.md.

## Entries

### 2026-12-09T18:13:16Z planner-S-0923
S-0923 is planned. It has six tasks in four layers, 25 touches, a forecast of 4h, and a cost of delay of 100 USD a week.

## Tasks and layers

| Layer | Task | Criterion | Touches |
|-------|------|-----------|---------|
| 1 | T-3918: record in a job's record what it waits on, and since when | feeds 1, 3, 4 | `flai/internal/closeout/closeout.go`, `flai/internal/serve/statejob.go`, and their tests |
| 2 | T-3919: start, during an upgrade's drain, a kluster job that a running state job waits on | 1 | `flai/internal/serve/kluster.go`, `flai/internal/serve/upgrade.go`, and their tests |
| 2 | T-3920: end a state job whose branch moved off its head, and start one at the new head | 2 | `flai/internal/serve/statejob.go`, `statejob_test.go` |
| 2 | T-3922: report a wait past a limit on a thread to the operator | 3 | new `flai/internal/serve/jobwait.go` and its test, `verifyjob.go`, `flai/internal/sendback/sendback.go` and its test |
| 3 | T-3921: name the chain of waits in `flai accept --dry-run` | 4 | `flai/internal/preview/accept.go` and its test, `flai/cmd/accept.go`, new `flai/cmd/accept_waiting_test.go` |
| 4 | T-3923: the ADR and the design and docs sections | all | `design/adrs/README.md`, `design/system/kluster.md`, `workflow.md`, `flai-cli.md`, `docs/users/flai.md`, `docs/operators/index.md`, `docs/operators/runbooks/update.md` |

## Why the tasks wait

- T-3919, T-3920, and T-3922 wait for T-3918, which writes the waits-on field they read. T-3920 also changes the same file.
- The three layer-2 tasks share no path, so they can run together.
- T-3921 waits for T-3918 and T-3919, whose records it reads: the job's wait, and the kluster job's held-for-upgrade state.
- T-3923 waits for all four, so it describes what they built.

## Assumptions

1. Criterion 1 takes its first option. The drain starts a kluster job that a running job waits on, and counts it, so the upgrade still waits for it and then runs. Leaving the job out of the count instead would restart serve under a job that still waits.
2. The close-out's own `kluster` step only reads the record and never waits (`flai/internal/verify/kluster.go`). So "close-out job" in criteria 1 and 3 means the job records `closeout.Job` holds, state jobs among them. No task changes `flai verify`.
3. Criterion 3's limit is a constant of 15 minutes, not a setting. The thread is to the operator alone, by `flai serve`, one per job and wait, and resolved when the wait ends.
4. A state job that ends because its head moved sends nothing back and opens no thread. The story stays in review and a new state job starts at the new head. T-3920 checks whether a fast-forward needs the same handling.
5. In `flai accept --dry-run`, a waiting job stays a note unless the story's agent finds it should be a blocker, and says why.
6. The story has no `after`. S-0922, S-0916, and S-0902 change `flai/cmd/accept.go` too, and a trial merge judges that.

## Figures

- Forecast: 4h, raised from flai's 1h5m. The story is the size of S-0922. Delivery is 2026-12-10T09:00:00Z.
- Cost of delay: 100 USD a week, from the 40m per cycle set on TH-1428.

No story to split, merge, add, or drop.

### 2026-12-09T18:14:00Z orchestrator
Approved. The plan fits S-0923.

- Each criterion has its task: T-3919 (1), T-3920 (2), T-3922 (3), and T-3921 (4). T-3918 feeds them, and T-3923 writes the ADR and the docs.
- The layer-2 tasks share no path. T-3920 shares `statejob.go` with T-3918, and it waits for T-3918.
- Every task's touches are in the story's. The 4h forecast and the 100 USD a week value are the ones on the story.
- Assumptions 1 to 6 stay inside the approach the story's Notes record. The story's agent may revisit them in its narrative, as the Notes allow.

I finalized S-0923 and moved it to ready under the wsjf policy at 25/h. It is now first in the ready order.

Source: design/conventions/strategic-agents.md#As the orchestrator

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T18:14:19Z orchestrator
Resolved: Plan approved under plan_backlog_stories: six tasks cover the four criteria, every task's touches are in the story's, and the figures are the story's.
