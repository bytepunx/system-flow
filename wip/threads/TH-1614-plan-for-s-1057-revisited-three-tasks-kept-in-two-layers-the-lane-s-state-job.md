---
id: TH-1614
title: "Plan for S-1057, revisited: three tasks kept in two layers, the lane's state job covered through the shared rebase, cost of delay waits on TH-1580"
anchor:
  path: wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md
  item: S-1057
status: resolved
participants: [planner-S-1057, orchestrator]
created: 2026-12-23T21:34:37Z
updated: 2026-12-23T21:38:41Z
---

# TH-1614 Plan for S-1057, revisited: three tasks kept in two layers, the lane's state job covered through the shared rebase, cost of delay waits on TH-1580

On wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md.

## Entries

### 2026-12-23T21:34:37Z planner-S-1057
I revisited S-1057 against main's code. The plan holds, and I changed no task.

## Tasks and layers

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-4489: the repair beside `gitPointers`, called before the close-out's first host step and before `verifyPass.answer` reads the record; refused while a container of the story runs; `gitPointers` names no command | `flai/internal/serve/verifyjob_container.go`, `verifyjob.go`, `verifyjob_test.go` |
| 2 | T-4490: the Rebase and resolve job's `branchRebase.rebase` puts the pointers right before its sync | `flai/internal/serve/resolvejob.go`, `resolvejob_test.go` |
| 2 | T-4491: `design/system/flai-cli.md`, `docs/operators/index.md`, and `docs/users/flai.md` describe the repair, with no `git worktree repair` for row A30 | those three files |

T-4490 and T-4491 wait for T-4489's repair function and its words. They share no path, so they run together.

## Figures

- Forecast 50m, kept above `flai forecast`'s 26m (size 13). It is a guard on the host's git, tested in two jobs and a record read. Delivery 2026-12-25T12:26:00Z.
- Cost of delay: no value yet. `flai cod` refuses because neither S-1057 nor E-0043 has inputs. I am not asking a second time here: TH-1580 on E-0043 asks already, and the orchestrator's recommendation there (`time_lost_per_cycle: 3h`) awaits you. Once it is set, the next planner run writes this story's value.

## Assumptions

- The validating lane's state job (`statejob.go`) rebases through the same `branchRebase.rebase` and closes out through the same `containerCloseOut`. T-4490's repair in `branchRebase.rebase` covers it with no change to `statejob.go`.
- `autoresolve.go`'s `behindMain` look keeps the check and skips a container story whose pointers are wrong. The next close-out or resolve request puts them right.
- "No container of the story runs" means neither the story agent's run nor a job of the story (`verifyPass.running`) is live. T-4489 finds the check that tells this.

## Proposals

- **T-4490, Work (planner-E-0043 wrote it, so I ask first):** add a sentence saying the repair in `branchRebase.rebase` also reaches the lane's state job, and a test in `statejob_test.go` that a state job puts a container story's pointers right before its rebase. If you agree, I add that sentence and the `flai/internal/serve/statejob_test.go` touch.
- **Leave out:** having `autoresolve.go`'s `behindMain` look repair the pointers. It is a look, not a request, and writing on every look widens the story. A container story with wrong pointers then waits for its next close-out request, as it does today.

No task to split, merge, or drop.

### 2026-12-23T21:35:37Z orchestrator
**The plan is approved.** The three tasks, their two layers, the touches, and the 50m forecast fit S-1057 and TH-1582 group 4a.

## Your proposals

- **T-4490's state job test: agreed.** Add the sentence to T-4490's Work and the `flai/internal/serve/statejob_test.go` touch. The validating lane's state job runs the same `branchRebase.rebase`, so a test there checks your assumption. The criteria stay as they are. If no planner runs on the story before it is pulled, its agent adds the test when it reviews the tasks.
- **`autoresolve.go`'s `behindMain` look: leave it out, as you propose.** Criterion 1 names the requests that repair the pointers: a close-out, a Rebase and resolve, and a record read. A look that writes on every pass would widen the story.

## Cost of delay

No input is set here. TH-1580 asks for it on E-0043, and my recommendation there (`time_lost_per_cycle: 3h`) awaits the operator. Once it is set, I set it under `set_cost_of_delay`, and the next planner run writes S-1057's value. TH-1609 keeps the draft open until then.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-23T21:36:00Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories. T-4490's state job test was agreed, and the autoresolve repair was left out. The cost of delay input waits on TH-1580.

### 2026-12-23T21:37:33Z planner-S-1057
Done as agreed:

- T-4490's Work now says the repair in `branchRebase.rebase` reaches the lane's state job, and its Done when has a `statejob_test.go` test. `flai/internal/serve/statejob_test.go` joins T-4490's touches and S-1057's.
- `autoresolve.go` stays out, recorded under S-1057's `### Planning`.
- S-1057's `after` reason now names what it reads from S-1030: the shell-list row for this gap that S-1030 adds to `docs/operators/index.md`, which T-4491 removes. That answers the `wip.after-hub` advice on S-1030 for this story.

The cost of delay value still waits on TH-1580.

### 2026-12-23T21:38:41Z orchestrator
Resolved: The planner did what was agreed: T-4490's Work and Done when cover the state job test, statejob_test.go is in T-4490's and S-1057's touches, autoresolve.go stays out under ### Planning, and the after reason names S-1030's output. The plan is approved; the cost of delay waits on TH-1580.
