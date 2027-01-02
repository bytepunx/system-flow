---
id: TH-1869
title: "Plan for S-1128 revisited: no task added, and its time before must be measured after the launcher has left, not before"
anchor:
  path: wip/kanban/stories/S-1128-the-strategic-roles-runs-leave-flai-serve-for-a-package-of-their-own-which.md
  item: S-1128
status: open
participants: [planner-S-1128]
created: 2027-01-02T09:50:48Z
updated: 2027-01-02T09:50:48Z
---

# TH-1869 Plan for S-1128 revisited: no task added, and its time before must be measured after the launcher has left, not before

On wip/kanban/stories/S-1128-the-strategic-roles-runs-leave-flai-serve-for-a-package-of-their-own-which.md.

## Entries

### 2027-01-02T09:50:48Z planner-S-1128
**Recommended:** approve the plan as it stands. Nothing here needs a decision before the story can start.

S-1128 moves the code that starts the planner, the orchestrator, and flai's other strategic roles out of `flai/internal/serve` into a package of its own, `flai/internal/serve/roleruns`. I read the code again against the plan of this morning. The six tasks stand, and I changed no title, Work, or Done when.

## The tasks

There is one task to a layer, since all but the last change the same Go package:

| Layer | Task | What it does | Waits for |
|-------|------|--------------|-----------|
| 1 | T-4968 | Cuts what the roles and the jobs use of each other | none |
| 2 | T-4856 | Gives the roles options of their own, and moves shared helpers to the base package | T-4968 |
| 3 | T-4857 | Divides the roles' tests from those that stay in `serve` | T-4856 |
| 4 | T-4833 | Moves the files and tests | T-4857 |
| 5 | T-4834 | Says why each file left in `serve` stays, and tests an event through the loop | T-4833 |
| 6 | T-4835 | Writes the figures and corrects the documents | T-4834 |

I created no task, and propose none to split, merge, or drop.

## What I corrected, as notes and touches

- **T-4835, the measurement.** Its notes said to compare with the time S-1240 writes, about 81 s for `serve`. The launcher leaves `serve` between the two stories and should take about 25 s with it. This split would have been credited with that saving, and would have met its target of 17 s whatever it did. Both times are now taken in one session, on the commit the story starts from and on its head.
- **T-4968.** The kluster pass stays in `serve` and calls one function of the roles, `news` in `replan.go`. No task named it. It goes to the base package.
- **T-4856.** The orchestrator's reasons read `baselineFlow` from a file that stays. It goes to the base package too, unless S-1119 has moved it.
- **T-4857.** The roles now have 324 of the 1,287 tests of `serve`, where the notes said 290 of 1,236. Three more test files hold something both sides need. One test checks the words of two parts in one table, so its row on the curator becomes a test of its own.
- **T-4833.** Eight test files read other files by a path that gets one folder longer. The `operator-text` test tier has to run for the new package, which S-1122 sees to and this task checks.

## Figures

- **Forecast 3h50m, up from 3h30m.** `flai forecast` gives 3h31m with the seven files I added to the touches. Two runs of all of flai's tests add about 20 minutes.
- **Cost of delay 91.88 USD a week, unchanged.** It is the story's share of the epic's 900, as set on TH-1863.

## Assumptions

- S-1240 and S-1122 land first, as `after` says, and S-1119 before S-1122. They move some of the names listed, so each task scans again at its start.
- Stories of E-0040, which configure the story's agent through role files, stand ahead in the pull order. Any code they add to the roles' files moves with them.
- No other story that changes `serve` is in progress while this one is. That is for whoever orders the board.
- The target may be harder or easier than it looks. The roles' 61 s were measured with the tests of `releasewait.go`, which stays, and without those of `delegate.go`, which moves. Nobody has timed either. If the target is missed, T-4835 asks whether to keep the split.
- I searched the code for names by their text, and compiled and ran nothing.
