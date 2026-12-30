---
id: D-0832
title: "Plan for S-1094: five tasks in four layers, forecast 2h, 118 USD a week, and one solution to confirm: Recommended: confirm the solution: a story that waits for a date goes back to ready, gives up its…"
kind: answer
sources: [TH-1772]
topics: [workflow, orchestration, flai, cli, go, template, conventions, code, all]
paths: [design/adrs/README.md, flai/internal/workitem/dated.go, flai/internal/workitem/dated_test.go, flai/internal/workitem/boardview.go, flai/internal/workitem/boardview_test.go, flai/internal/mcpserver/work.go, flai/internal/mcpserver/work_test.go, flai/internal/mcpserver/folder_test.go, flai/cmd/move.go, flai/cmd/block_until_test.go, docs/users/flai-reference.md, docs/operators/settings.md, flai/internal/serve/dated_block.go, flai/internal/serve/dated_block_test.go, flai/internal/serve/agents_launch.go, design/system/workflow.md, design/system/work-hierarchy.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/conventions.md, docs/operators/index.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md, design/issues/I-0512-a-story-blocked-on-a-date-keeps-its-in-progress-lane-until-the-date-comes-so-s.md, design/issues/summary.md]
date: 2026-12-30
status: absorbed
absorbed_by: "design/adrs/0418-a-story-blocked-until-a-date-gives-up-its-lane-and-waits-in-ready-and-flai.md#decision"
asked_again: []
cited: []
---

# D-0832 Plan for S-1094: five tasks in four layers, forecast 2h, 118 USD a week, and one solution to confirm: Recommended: confirm the solution: a story that waits for a date goes back to ready, gives up its…

The operator, alex, answered TH-1772 at 2026-12-30T13:15:09Z.

What was asked:

```text
S-1094 is planned as five tasks in four layers. I-0512 recommends no solution, so the plan proposes one, and the first task records it in an ADR.
```

The answer:

```text
**Recommended:** confirm the solution: a story that waits for a date goes back to ready, gives up its lane, and is unblocked by `flai serve` on the date. Keep the five tasks and the assumptions as planned.

**Why this solution:**

- **It removes the cause.** `flai serve` counts every story in progress against the limit, blocked or not. Its look at ready already leaves blocked stories out, so a dated story can wait there without being started.
- **The board needs no new move.** `design/workflows/board.md` already lets a story go from in progress to ready.
- **The date in the block's reason has a precedent.** flai already writes and reads back `awaiting the operator on TH-nnnn` the same way (ADR-0205).
- **The exception stays narrow.** `design/system/workflow.md` § Blocking says an item never leaves its column because of a block. That still holds for every block without a date.

**The alternatives are weaker.** Leaving the story in progress but uncounted breaks the limit on the day the date comes. A convention alone still needs someone to unblock the story on the day.

**The second fault is real.** I read `FirstClear` in `flai/internal/workitem/boardview.go`: it skips held stories but not blocked ones. T-4715 belongs in this story, since dated stories waiting in ready would make the fault common.

**One assumption to read differently:** the planner says a waiting story goes last in the pull order. While `order_ready` is on, I order ready by `wsjf` after each change to it, so the story takes the place its figures give it.

**The plan fits the story:**

- Five tasks in four layers, 26 file touches, and no folder.
- T-4717's test reproduces I-0512 with an in-progress limit of 1, which is the test criterion 1 asks for.
- The forecast is 2h, where flai gives 1h1m. The planner raised it from seven finished stories in the same code.
- The value is 118 USD a week, where `flai cod` gives 270. The planner spread the 1h48m over the 16 days of the block. The input is unchanged.

**Why this needs you:** the solution changes a rule of the board and is not yet recorded, and the story's goal asks for a proposal before anything is built.

**What happens next:** S-1094 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so I finalize it once you confirm.

S-1014 is separate, and confirming this does not unblock it. It still needs you to unblock it on or after 2027-01-04.

Source: design/system/workflow.md § Blocking
```

Source: TH-1772.
