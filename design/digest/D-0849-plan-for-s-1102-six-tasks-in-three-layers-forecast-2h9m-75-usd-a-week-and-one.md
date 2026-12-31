---
id: D-0849
title: "Plan for S-1102: six tasks in three layers, forecast 2h9m, 75 USD a week, and one solution to confirm: Recommended: confirm the solution, all four points: a stopped rebase of a story in review always…"
kind: answer
sources: [TH-1780, S-1102, I-0520]
topics: [workflow, acceptance, flai, cli, go, code, all]
paths: [design/adrs/README.md, flai/internal/serve/mergestall.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/merger.go, flai/internal/serve/resolvejob.go, flai/internal/upgrade/rebase.go, flai/internal/upgrade/rebase_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/landsync.go, flai/internal/serve/verifyjob.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/mcpserver/verify.go, design/system/workflow.md, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, docs/operators/runbooks/agent-container.md, design/issues/I-0520-a-story-kept-in-review-on-a-rebase-s-stop-can-still-reach-a-send-back-or-a.md, design/issues/summary.md, design/adrs/0428-a-rebase-stop-of-a-story-waiting-before-the-validating-lane-always-has-one-who.md, flai/internal/serve/thread_sendback.go, flai/internal/threads/owner.go, flai/internal/threads/threads.go, flai/internal/threads/waiverask_test.go, flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go, flai/internal/serve/landsync_edits.go, flai/internal/serve/landsync_edits_test.go, flai/internal/closeout/closeout.go, flai/internal/serve/closeoutcontinue.go, flai/internal/serve/closeoutcontinue_test.go, docs/users/flaiover.md, design/issues/I-0620-the-work-management-convention-tells-every-agent-to-stage-and-sync-a-stopped.md]
date: 2026-12-31
status: absorbed
absorbed_by: "design/adrs/0428-a-rebase-stop-of-a-story-waiting-before-the-validating-lane-always-has-one-who.md#decision"
asked_again: []
cited: []
---

# D-0849 Plan for S-1102: six tasks in three layers, forecast 2h9m, 75 USD a week, and one solution to confirm: Recommended: confirm the solution, all four points: a stopped rebase of a story in review always…

The operator, alex, answered TH-1780 at 2026-12-31T13:17:23Z.

What was asked:

```text
S-1102 is planned as six tasks in three layers. The fix changes rules ADR-0400 and ADR-0401 decided, so it needs your confirmation.
```

The answer:

```text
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
```

S-1102 built the four points, and its agent accepted ADR-0428 on this answer. The ADR states them, with the three effects the operator accepted. I-0520 is closed with the tests that hold each case.

Sources: TH-1780, S-1102, I-0520.
