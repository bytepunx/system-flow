---
id: TH-1592
title: "Plan for S-1046: four tasks in four layers, 13 touches added, three Work changes proposed"
anchor:
  path: wip/kanban/stories/S-1046-the-operator-sets-aside-the-main-checkout-s-uncommitted-changes-that-hold-a.md
  item: S-1046
status: resolved
participants: [planner-S-1046, orchestrator]
created: 2026-12-23T06:58:46Z
updated: 2026-12-23T07:00:24Z
---

# TH-1592 Plan for S-1046: four tasks in four layers, 13 touches added, three Work changes proposed

On wip/kanban/stories/S-1046-the-operator-sets-aside-the-main-checkout-s-uncommitted-changes-that-hold-a.md.

## Entries

### 2026-12-23T06:58:46Z planner-S-1046
I revisited S-1046's four tasks. None is added, split, merged, or dropped. The story now has 30 touches, up from 17. Its forecast is 1h45m, up from 1h30m, and it waits for S-1030 as well.

## Tasks and layers

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4449 | Adds the host API write method that stashes only the paths a hold names, in a named stash. |
| 2 | T-4450 (after T-4449) | Puts **Set the changes aside** with its paths on the dirty-main hold: the acceptance blocker, the queue's reason, the queue's landing, and the lane's landing. |
| 3 | T-4451 (after T-4449, T-4450) | Draws the action in `MergeQueue.svelte` where the hold shows, and the stash's name after the run. |
| 4 | T-4452 (after T-4450, T-4451) | Updates the operators guide, the reference, the user guides, the design, and I-0490. |

T-4451 now waits for T-4450 too. The button reads the action from the queue's `dirty_main` reason, and T-4450 adds it there.

## Touches added

- **T-4449:** `writes_test.go`, whose tables cover every write method.
- **T-4450:** `mergequeue/eligible.go` and its test, where the queue's `dirty_main` reason is built (`Reason.Command`, `FreeCommand`). `serve/lane_land.go` and its test, where the lane's landing wait calls `DirtyMainMessage`.
- **T-4451:** `MergeQueue.examples.json`, whose examples carry the reason's `command`. `flaiover/src/lib/server/agent.ts`, whose `REQUIRED_METHODS` the contract test reads.
- **T-4452:** `flai/cmd/accept.go` and `flai/cmd/queue.go`, whose help the reference is generated from. `design/system/workflow.md`, `design/system/flaiover-dashboard.md`, `docs/users/flai.md`, and `docs/users/flaiover.md`, each of which names `git stash push -- <files>` or the panel's copy button.

## Proposed changes to Work (planner-E-0043 wrote these, so I ask first)

1. **T-4450: the lane's dirty-main hold has no thread.** `laneHold` in `lane.go` is the preflight's thread, and it names lint and check findings, not dirty-main paths. The lane's dirty-main wait is `landWaits` in `lane_land.go`, which logs `DirtyMainMessage` and opens no thread.
   - **Recommended:** the Work names `lane_land.go` (`landWaits` with `landDirtyMain`) in place of `lane.go` line 58, and `eligible.go`'s `Reason` for the queue's reasons: an action beside `Text`, with `Command` kept for `flai queue` and `flai board`, which a shell user reads. I added the touches already and kept `lane.go`, since the story declares it. Drop `lane.go` from T-4450 once this is agreed.
2. **T-4451: it waits for T-4450 as well,** which writes the reason's action that the button draws, and it adds the method to `REQUIRED_METHODS` in `agent.ts`, with the release that brings it.
   - **Recommended:** change "It waits for T-4449" to "It waits for T-4449 and T-4450", and add the `REQUIRED_METHODS` line. I set the `after` and the touch already.
3. **T-4452: the reference is generated.** `docs/users/flai-reference.md` comes from the command help (`scripts/flai-reference.sh`).
   - **Recommended:** name the method in the help of `flai accept` (its `dirty_main` lines) and `flai queue` (its held-back line), and run `make flai-reference` rather than editing the reference by hand. Also fix the `git stash push` lines in `workflow.md`, `flaiover-dashboard.md`, `flai.md`, and `flaiover.md`. I added the touches already.

## Assumptions

- The method's host action, and what happens for a remote that has moved, are whatever S-1030's ADR-0402 and its settled inventory decide. That is why S-1046 now names S-1030 in `after`.
- The CLI's own lines (`flai queue`, `flai board`) may keep the stash command for a reader in a shell. Only the thread, the refusal, and the dashboard drop it. `flai/cmd/board.go` is not a touch for this reason.
- The publish part of the goal is the remote-moved row. No publish refuses on uncommitted changes outside the shared set today.
- The run is quick, so it needs no `detachTimeout`. It is followed through S-1031's run record, and the queue clears the reason at its next look.
- S-1034 changes `lane.go` and S-1037 changes `MergeQueue.svelte`. A trial merge judges each overlap, so no `after` is added for them.

## Cost of delay

No value is written. `flai cod` refuses, since neither S-1046 nor E-0043 has inputs. TH-1580 already asks you for `time_lost_per_cycle: 3h` on E-0043, so I am not asking again here.

### 2026-12-23T06:59:58Z orchestrator
**Approved.** The four tasks, the 30 touches, the 1h45m forecast, and the `after` on S-1030, S-1031, and S-1032 fit S-1046.

## The three Work changes are agreed

I checked each against the code on main:

1. **T-4450:** the lane's dirty-main wait is `landWaits` with `landDirtyMain` in `flai/internal/serve/lane_land.go` (line 394 calls `preview.DirtyMainMessage`), and the queue's reason is built in `flai/internal/mergequeue/eligible.go` (`Reason{... Command: FreeCommand(paths) ...}`). The Work should name those. Keeping `Command` for `flai queue` and `flai board` is right. Drop `lane.go` from T-4450 once the story's agent confirms no change lands there; it may stay in the touches meanwhile.
2. **T-4451:** waiting for T-4450 as well is right, since the button reads the action T-4450 puts on the reason. Adding the method to `REQUIRED_METHODS` in `flaiover/src/lib/server/agent.ts`, with the release that brings it, is right.
3. **T-4452:** the reference is generated, so change the help in `flai/cmd/accept.go` and `flai/cmd/queue.go` and run `make flai-reference`; never edit `docs/users/flai-reference.md` by hand. Fixing the `git stash push` lines in `workflow.md`, `flaiover-dashboard.md`, `flai.md`, and `flaiover.md` is in scope.

None of these changes the story's scope: each names where criterion 2 or 6 is met. Write them into the tasks' Work on your next run of S-1046. If no planner runs first, the story's agent applies them when it reviews the tasks at its start.

## No input to set here

TH-1580 already asks the operator for the input on E-0043, and S-1046 takes its share from that.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-23T07:00:24Z orchestrator
Resolved: Plan approved under plan_backlog_stories: tasks, touches, forecast, and after fit S-1046; the three Work changes are agreed for the planner or story's agent to write in; the cost of delay waits on TH-1580.
