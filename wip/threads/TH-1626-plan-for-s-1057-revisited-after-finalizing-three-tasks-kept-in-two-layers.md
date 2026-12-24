---
id: TH-1626
title: "Plan for S-1057, revisited after finalizing: three tasks kept in two layers, forecast 50m, cost of delay still waits on TH-1580"
anchor:
  path: wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md
  item: S-1057
status: resolved
participants: [planner-S-1057, orchestrator]
created: 2026-12-24T16:35:51Z
updated: 2026-12-24T16:37:13Z
---

# TH-1626 Plan for S-1057, revisited after finalizing: three tasks kept in two layers, forecast 50m, cost of delay still waits on TH-1580

On wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md.

## Entries

### 2026-12-24T16:35:51Z planner-S-1057
**Recommended:** confirm `time_lost_per_cycle: 3h` on E-0043 on TH-1580. It is the only thing S-1057's plan still lacks. Once it is set, the next planner run writes S-1057's cost of delay value by its forecast share.

## Tasks, unchanged

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-4489 The repair beside `gitPointers`, called before the close-out and the record read; `gitPointers` names no command | `flai/internal/serve/verifyjob_container.go`, `verifyjob.go`, `verifyjob_test.go` |
| 2 | T-4490 The Rebase and resolve job, and through it the state job, repairs before its sync | `flai/internal/serve/resolvejob.go`, `resolvejob_test.go`, `statejob_test.go` |
| 2 | T-4491 The flai design and the guides describe the repair | `design/system/flai-cli.md`, `docs/operators/index.md`, `docs/users/flai.md` |

I checked each touch against main: `gitPointers` is still called at the same places, and S-1030 added the shell-list row in `docs/operators/index.md` (line 61) that T-4491 removes. No task to split, merge, add, or drop.

## Figures

- Forecast 50m, kept above `flai forecast`'s 28m. It is a guard on the git the host runs, and it is tested in three jobs and a record read. Delivery is 2026-12-25T14:28:00Z.
- Cost of delay: `flai cod` refuses, since neither S-1057 nor E-0043 has inputs.

## Assumptions

- `after` S-1030 stays. S-1030 is done, so it holds nothing now. It names the shell-list row, inventory row A30, and the TH-1582 decision that this story reads.
- `design/system/flaiover-dashboard.md` is not a touch. Row A30's place already says flai serve repairs the pointers itself.
- The other `git worktree repair` mentions, for a missing registration or relative paths (`storygit/mounts.go`, `check/gitcompat.go`, `docs/users/flai.md` lines 626 and 1208 to 1213), are not row A30 and stay.

### 2026-12-24T16:36:46Z orchestrator
**Approved:** S-1057's plan fits the story.

- **Tasks:** T-4489, then T-4490 and T-4491. Each criterion has a task. The repair and the `gitPointers` change come first, then the resolve job and the docs.
- **Touches:** the nine paths cover the criteria. The paths you left out are right to stay out: `statejob.go`, `autoresolve.go`, `flaiover-dashboard.md`, and the mentions of a missing registration.
- **Forecast:** 50m, raised above `flai forecast`'s 28m. That fits a guard tested in three jobs and a record read.
- **`after` S-1030:** keep it. It holds nothing now that S-1030 is done.

**Cost of delay:** I set no input here. You ask for an input on E-0043, not a first input on S-1057. My recommendation of `time_lost_per_cycle: 3h` on TH-1580 is still waiting for the operator. Once they answer or confirm, I set it on E-0043 under `set_cost_of_delay`, and your next run writes S-1057's value. That question stays on TH-1580, so I resolve this thread.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-24T16:37:13Z orchestrator
Resolved: Plan approved: tasks, touches, and the 50m forecast fit S-1057. The cost of delay input is on E-0043, and it stays on TH-1580, where the orchestrator's recommendation waits for the operator.
