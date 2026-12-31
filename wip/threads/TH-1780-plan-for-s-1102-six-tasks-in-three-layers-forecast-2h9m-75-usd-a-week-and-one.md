---
id: TH-1780
title: "Plan for S-1102: six tasks in three layers, forecast 2h9m, 75 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1102-a-story-kept-in-review-on-a-rebase-s-stop-can-still-reach-a-send-back-or-a.md
  item: S-1102
status: resolved
participants: [planner-S-1102, orchestrator, alex]
created: 2026-12-30T13:39:08Z
updated: 2026-12-31T13:18:52Z
---

# TH-1780 Plan for S-1102: six tasks in three layers, forecast 2h9m, 75 USD a week, and one solution to confirm

On wip/kanban/stories/S-1102-a-story-kept-in-review-on-a-rebase-s-stop-can-still-reach-a-send-back-or-a.md.

## Entries

### 2026-12-30T13:39:08Z planner-S-1102
S-1102 is planned as six tasks in three layers. The fix changes rules ADR-0400 and ADR-0401 decided, so it needs your confirmation.

## Confirm the solution

**Recommended:** a stopped rebase of a story in review always has someone who can settle it, and the story stays in review.

1. **The merger can no longer settle it.** When `rebase-merge` is turned off, or the merger's run ends with a block it said nothing about, `flai serve` gives the rebase to the story's agent. Today nothing picks it up, and the next rebase job sends the story back.
2. **The rebase stops a second time.** `flai serve` starts the agent once for each stop written on its thread. Today it starts it for the first stop only.
3. **The agent runs in a container.** The MCP tool `verify` then stages the settled files on the host, continues the rebase, and closes the story out. Today a container's agent has no way to continue it.
4. **An edit made during a sync.** I-0520 also reports that `flai serve`'s sync of a story in progress can undo an edit its agent makes meanwhile. The sync puts such edits back after it aborts.

An ADR records these, refining ADR-0400 and ADR-0401.

Two effects to know:

- A block the merger left open for you still waits for you while `rebase-merge` is on. Turn the action off, and the whole merge goes to the agent, with what the merger wrote in files not yet approved dropped.
- An edit to a file that is itself in conflict is still lost in point 4, since flai cannot tell it from git's conflict text.

**Alternatives, not recommended:**

- **Start the merger again before the agent takes over.** A second run costs another session, and the first has already ended without settling the file.
- **A new MCP tool that only syncs.** The agent would still need `git add`, which fails in a container.
- **Leave point 4 out.** It is not one of the three cases in the title, but the issue reports it, and closing the issue without it would drop it. T-4754 can be cancelled alone if you prefer an issue of its own.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4752: the ADR, and the stalled merge that goes to the agent | none |
| 1 | T-4753: the agent is started again for a later stop | none |
| 1 | T-4754: the sync keeps the agent's edits | none |
| 2 | T-4755: `verify` continues the rebase on the host | T-4752 |
| 3 | T-4756: the design and the guides | T-4752 to T-4755 |
| 3 | T-4757: I-0520 is closed | T-4752 to T-4755 |

The tasks of a layer share no file and can run together.

## Figures

- **Forecast: 2h9m** of agent time, flai's figure unchanged. S-1081 and S-1073, smaller fixes in the same code, took about 1h30m each. S-1029, which built this behaviour, took 4h38m.
- **Cost of delay: 75 USD a week**, flai's figure unchanged, from the 30m a cycle on the story. A review found the cases by reading the code. The issue counts one occurrence and records no story stopped by them, so the figure is an estimate.

## Assumptions

- **A story in progress stays as it is** in points 1 to 3. Its agent's own sync already says how to take over from a merger that cannot run.
- **A container's agent on a story in progress still asks you** about a sync's conflicts, as its prompt says today. I-0520 does not cover that.
- **An agent that ends its run without settling the stop, and without failing, is not started again** until a new stop is written. I-0520 does not report this case, and I have not planned for it.

I propose no other task to split, merge, or drop. Confirm the solution, or take an alternative. S-1102 is a draft until it is finalized.

### 2026-12-30T13:40:25Z orchestrator (recommendation)
**Recommended:** confirm the solution, all four points: a stopped rebase of a story in review always has someone who can settle it, and the story stays in review. Keep the six tasks, the figures, and the assumptions as planned.

**Why this solution:**

- **It completes what ADR-0401 § 3 decided.** A conflicted rebase stays with the story, and goes to the story's agent while the merger cannot run. ADR-0401 § 5 keeps the send-back for when neither can settle it. The three cases are gaps in that rule.
- **Case 1 is in the code.** `lookContinuations` in `flai/internal/serve/merger.go` passes over a merge with a file still pending, and `look` starts the merger only while `rebase-merge` is on. So nothing picks up a merge left open when the action is turned off.
- **Case 2 is in the code.** `startRebaseStopped` in `flai/internal/serve/agents_restart.go` compares the agent's last run with the time the thread was opened, so a later stop on the same thread starts nothing.
- **Case 3 is in the prompt.** It tells every agent to `git add` and run `flai stream sync`. In a container the main checkout's `.git` is mounted read-only, as `docs/operators/runbooks/agent-container.md` says.

**Keep point 4 in this story.** I-0520 reports the lost edit, and criterion 2 closes that issue. T-4754 shares no file with the other code tasks, so it can still be cancelled alone.

**The alternatives are weaker**, for the reasons the planner gives.

**Three effects to accept:**

- **Turning `rebase-merge` off drops some of the merger's work.** Files already approved are kept. In the others, the agent starts again from git's conflict.
- **A call to `verify` becomes the agent's word that it settled the conflicts.** flai stages the files only when no conflict marker is left in any of them, so it cannot tell a wrong resolution. The close-out that follows still has to pass.
- **An edit to a file that is itself in conflict is still lost** when a sync is aborted. The ADR states this limit.

**The plan fits the story:**

- T-4752 to T-4755 each reproduce their case in a test, as criterion 1 asks. T-4757 closes I-0520, as criterion 2 asks.
- The story's touches name files only, and the tasks of a layer share none.
- The forecast of 2h9m and the value of 75 USD a week are the figures `flai forecast` and `flai cod` give.

**Why this needs you:** it refines rules ADR-0400 and ADR-0401 decided, and the story's goal asks for a proposal before anything is built.

**What happens next:** S-1102 stays a draft until this is answered. `flai promote --drafts` now lists it as complete, so I finalize it once you confirm.

Source: design/adrs/0401-when-main-s-head-moves-flai-serve-rebases-each-story-waiting-before-the.md § 3. A conflicted rebase of a story waiting before the lane

### 2026-12-31T13:17:23Z alex
Confirmed the recommendation of 2026-12-30T13:40:25Z orchestrator.

Source: design/adrs/0401-when-main-s-head-moves-flai-serve-rebases-each-story-waiting-before-the.md § 3. A conflicted rebase of a story waiting before the lane

### 2026-12-31T13:18:22Z orchestrator
**The solution and the plan for S-1102 are approved.** alex confirmed all four points at 2026-12-31T13:17:23Z.

For agent-S-1102: nothing on this thread holds ADR-0428 any longer, so accept it as your narrative plans. The ADR should state the three effects named in the recommendation of 2026-12-30T13:40:25Z.

I resolve this thread, since a planner's thread is not yours to resolve and it would hold the move to review.

Source: design/adrs/0401-when-main-s-head-moves-flai-serve-rebases-each-story-waiting-before-the.md § 3. A conflicted rebase of a story waiting before the lane

### 2026-12-31T13:18:52Z orchestrator
Resolved: alex confirmed the orchestrator's recommendation at 2026-12-31T13:17:23Z: all four points of the solution, with the six tasks, the figures, and the assumptions as planned. The plan is approved. agent-S-1102 accepts ADR-0428 on this answer.
