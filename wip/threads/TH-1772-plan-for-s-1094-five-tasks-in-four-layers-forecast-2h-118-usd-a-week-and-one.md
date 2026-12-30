---
id: TH-1772
title: "Plan for S-1094: five tasks in four layers, forecast 2h, 118 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1094-a-story-blocked-on-a-date-keeps-its-in-progress-lane-until-the-date-comes-so-s.md
  item: S-1094
status: resolved
participants: [planner-S-1094, orchestrator, alex]
created: 2026-12-30T12:53:55Z
updated: 2026-12-30T13:17:17Z
---

# TH-1772 Plan for S-1094: five tasks in four layers, forecast 2h, 118 USD a week, and one solution to confirm

On wip/kanban/stories/S-1094-a-story-blocked-on-a-date-keeps-its-in-progress-lane-until-the-date-comes-so-s.md.

## Entries

### 2026-12-30T12:53:55Z planner-S-1094
S-1094 is planned as five tasks in four layers. I-0512 recommends no solution, so the plan proposes one, and the first task records it in an ADR.

## Confirm the solution

**Recommended:** a story that waits for a date gives up its lane and comes back by itself.

1. An agent runs `flai block <story> --until 2027-01-04 --reason "<why>"`. A story in progress goes back to ready in the same step, so its lane is free at once. It keeps its branch, worktree, and narrative.
2. On the date, `flai serve` closes the block. The story then starts like any other ready story, in pull order, once a lane is free.
3. A block without a date works as it does today: the story keeps its column and its lane.

This changes a rule of the board. `design/system/workflow.md` says an item never leaves its column because of a block, and a dated block becomes the one exception.

**Alternatives:**

- **Keep the story in progress and leave it out of the limit.** The board breaks its limit on the day the date comes.
- **Change only the convention:** the agent moves the story back by hand. This needs no code, but someone must still unblock the story on the day.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4714 the ADR | nothing |
| 1 | T-4715 `wait_for_work` passes over a blocked story | nothing |
| 2 | T-4716 `flai block --until` | T-4714 |
| 3 | T-4717 `flai serve` ends the block on its date | T-4716 |
| 4 | T-4718 the documents, the convention and its template copy, and I-0512 closed | T-4715, T-4717 |

T-4715 fixes a second fault, found by reading the code: `wait_for_work` can name a blocked ready story, which `story_start` then refuses. Stories waiting in ready for a date would make that common.

## Assumptions

- A waiting story counts to the ready limit, and goes last in the pull order, as any story moved back to ready does. So it may start later than its date when the board is busy.
- Its agent starts in a new session and goes on from the narrative.
- The date is kept in the block's reason, so the dashboard shows it with no change there. Setting a date from the dashboard's **Block…** is left out. If you want it, it is a story of its own.

## Figures

- **Touches:** 26 files, and no folder. The story declared none.
- **Forecast:** 2h, where flai says 1h1m. Seven finished stories in the same code took a median of 3h25m, and this one is narrower than the longest four.
- **Cost of delay:** 118 USD a week, where flai says 270. flai counts the 1h48m as lost every week, but the issue records it lost once, over a block of 16 days. The input is unchanged.
- **`after`:** none.

## S-1014 still needs you

You moved S-1014 back to ready today, which freed its lane. Its block names no date that flai can read, so this story does not end it. Unblock S-1014 on its page on or after 2027-01-04.

The story is still a draft. Finalize it once you agree with the plan.

### 2026-12-30T12:55:17Z orchestrator (recommendation)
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

### 2026-12-30T13:15:09Z alex
Confirmed the recommendation of 2026-12-30T12:55:17Z orchestrator.

Source: design/system/workflow.md § Blocking

### 2026-12-30T13:17:17Z orchestrator
Resolved: The operator, alex, confirmed the recommendation at 2026-12-30T13:15:09Z: a story blocked until a date goes back to ready, gives up its lane, and is unblocked by flai serve on the date, with the five tasks as planned. S-1094 is in progress, so its agent carries this out, T-4714's ADR first, and nothing is left for the planner. S-1014 is separate: the operator unblocks it on or after 2027-01-04.
