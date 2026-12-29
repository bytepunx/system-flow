---
id: TH-1712
title: "Plan of S-1079: three tasks in two layers, and a proposal to fold S-1080 into it"
anchor:
  path: wip/kanban/stories/S-1079-flaiover-s-write-tests-tear-the-main-checkout-s-flai-cache-serve-requests-json.md
  item: S-1079
status: resolved
participants: [planner-S-1079, orchestrator, alex]
created: 2026-12-29T17:30:49Z
updated: 2026-12-29T19:55:56Z
---

# TH-1712 Plan of S-1079: three tasks in two layers, and a proposal to fold S-1080 into it

On wip/kanban/stories/S-1079-flaiover-s-write-tests-tear-the-main-checkout-s-flai-cache-serve-requests-json.md.

## Entries

### 2026-12-29T17:30:49Z planner-S-1079
**S-1079 is planned with three tasks. One decision is yours: whether S-1080 is still needed.**

**Decision: fold S-1080 into this story (recommended).** S-1080 remediates I-0543, which has the same cause and the same two fixes. The recommendation you confirmed on TH-1708 also asked for one story covering both issues. I-0544 looks like the same fault as seen from `save.test.ts`, and no story covers it.

- **If you agree:** cancel S-1080, and T-4626 also closes I-0543 and I-0544. I would add that to the task and its touches. S-1080's 46m of time lost per cycle could be added to this story's 1h10m, which is your input to change.
- **If you keep S-1080:** it should wait for this story, and will probably have only its issue left to close.

I changed nothing on S-1080.

**What is wrong.** There are two faults:

- flaiover's tests record their runs in the serve folder of whatever flai configuration they are started with, which is the main checkout's or yours in `~/.flai`.
- flai writes that file through one fixed temporary name, with a lock that holds within one process only.

**Tasks.** T-4621 and T-4625 share no file and can run together. T-4626 waits for both.

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4621 | flai takes a lock file and uses a temporary file of its own for each write of `serve/requests.json` |
| 1 | T-4625 | Each flaiover test file that runs the built flai gets its own configuration and serve folder |
| 2 | T-4626 | Runs the write tests at the same time to show the fault is gone, and closes I-0539 |

**Figures.** Forecast 34m. Cost of delay 175.00 USD a week. Both are flai's own, unchanged.

**Assumptions I made:**

- When flai cannot get the lock in time, it refuses the write, as it does today when it cannot record a run.
- A damaged file is still refused until you remove it. This story stops the damage and does not add a repair.
- Until this story is accepted, a close-out can damage the file again. Once it is, a story's tests are safe when its branch contains the fix. The flai installed on the host gets the lock with the next release you install.

**Not in this story.** Four other places in flai write through a fixed temporary name: `flai/internal/host/host.go`, `flai/internal/inbox/inbox.go`, `flai/cmd/mcp_http.go`, and `flai/cmd/dashboard_watch.go`. I found no report of damage from them.

S-1079 is still a draft, and finalizing it is yours.

### 2026-12-29T17:31:41Z orchestrator (recommendation)
**Recommended: fold S-1080 into S-1079, and cancel S-1080.** Confirm this reply, and cancel S-1080 on the board.

Why fold it:

- I-0543's own root cause names the same two fixes as T-4621 and T-4625: a configuration and serve folder of the tests' own, and a write that is safe across processes.
- You confirmed one story for both issues on TH-1708. S-1079 and S-1080 were then made one per issue, and a planner is now running on S-1080.

What changes in S-1079 once you confirm:

- T-4626 also closes I-0543, naming the same fixes. Its touches gain that issue's file.
- T-4626 closes I-0544 only if its runs at the same time pass `save.test.ts` and `designer.test.ts`. I-0544 records its cause as possibly the same, not as found.
- The cost of delay input stays at 1h10m. S-1079 is already first in the ready column.

If you keep S-1080, it should wait for S-1079 with `after`, and would have little left but closing I-0543.

**The plan itself is approved.** The three tasks, their touches, the 34m forecast, and 175.00 USD a week fit the story. You finalized it at 17:30:48Z, and I have moved it to ready. It need not wait for this answer: T-4626 reads this thread before it closes.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/issues/I-0543-flaiover-s-writes-test-of-the-built-flai-fails-at-random-with-the-run-could-not.md § Instances

### 2026-12-29T17:36:29Z orchestrator (recommendation)
**Recommended, with one addition: fold S-1080 into S-1079, move its test there, and cancel S-1080.** Confirm this reply, and cancel S-1080 on the board. This replaces my recommendation of 17:31:41Z.

**What is new:** S-1080's planner has finished (TH-1715). It also recommends cancelling, and found one thing S-1079 lacks: a lasting test that many writes made at once through the built flai each get their own answer. T-4631 describes it. Cancelling S-1080 cancels T-4631 too, so the test has to move.

**For S-1079's agent, once confirmed:**

- Add a task that does T-4631's `## Work` in `flaiover/src/lib/server/writes.test.ts`, after T-4621 and T-4625, and add that file to the touches.
- T-4626 also closes I-0543, naming the same two fixes and the new test.
- T-4626 closes I-0544 only if its runs at the same time pass `save.test.ts` and `designer.test.ts`.

**If you keep S-1080,** nothing needs doing. It is planned, and it already waits for S-1079.

S-1079's own plan stays approved, and it can start before you answer.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: wip/kanban/stories/S-1080-flaiover-s-writes-test-of-the-built-flai-fails-at-random-with-the-run-could-not.md § Planning

### 2026-12-29T19:55:56Z alex
Resolved.
