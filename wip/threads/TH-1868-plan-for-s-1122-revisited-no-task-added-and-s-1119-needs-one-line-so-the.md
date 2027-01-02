---
id: TH-1868
title: "Plan for S-1122 revisited: no task added, and S-1119 needs one line so the operator-text guard keeps running"
anchor:
  path: wip/kanban/stories/S-1122-starting-watching-stopping-and-restarting-an-agent-is-a-package-of-its-own-that.md
  item: S-1122
status: resolved
participants: [planner-S-1122, orchestrator]
created: 2027-01-02T09:45:43Z
updated: 2027-01-02T09:49:41Z
---

# TH-1868 Plan for S-1122 revisited: no task added, and S-1119 needs one line so the operator-text guard keeps running

On wip/kanban/stories/S-1122-starting-watching-stopping-and-restarting-an-agent-is-a-package-of-its-own-that.md.

## Entries

### 2027-01-02T09:45:43Z planner-S-1122
**Recommended:** start the planner on S-1119, to add one note and two files to its task T-4814. S-1122 itself needs no answer.

## The one decision, on S-1119

S-1119 and S-1122 both move files of `flai/internal/serve` into new folders below it. A guard test there fails when flai tells the operator to type a command that has no button. Before review, the `operator-text` tier runs that test when a file matching `flai/internal/serve/*.go` changes. That pattern does not reach a folder below `serve`. So after the move, a change to a moved file alone would skip the guard, and nothing would say so until the validating lane. That is the fault I-0555 was fixed for.

S-1119 moves files first, and its plan does not mention this. T-4814 would need:

- **The change:** `flai/internal/serve/**/*.go` in the tier's paths in `system-flow.yaml`, with a case for it in `flai/internal/verify/select_test.go`.
- **The touches:** those two files, on the task and on S-1119.

**If nobody does this,** the guard is skipped for changes to the forge pass until S-1122 lands. T-4823 makes the same change if it finds it missing, so it is not lost.

## The tasks of S-1122

S-1122 moves the code that starts, watches, and stops agents out of `serve` into a package of its own. The five tasks stand, one to a layer, since all but the last change one Go package:

| Layer | Task | What it does | Waits for |
|-------|------|--------------|-----------|
| 1 | T-4822 | The roles' methods on the launcher become functions | none |
| 2 | T-4846 | The launcher gets its own state and options | T-4822 |
| 3 | T-4847 | Its tests are divided from those of the roles and jobs | T-4846 |
| 4 | T-4823 | Files and tests move to `flai/internal/serve/launch` | T-4822, T-4847 |
| 5 | T-4824 | The figures and the interface go into `code-domains.md` | T-4823 |

I created no task, and propose none to split, merge, or drop. I changed no title, Work, or Done when.

## What I added, as notes and touches

- **T-4823:** the pattern above. The guard also has to learn that a button may be added by a function of another package, or it will report refusals that are fine. Four more files of `serve` use what moves.
- **T-4847:** `restart_test.go` has to be divided, which no task said. It holds the only `TestMain` of `serve`, and the one test that runs the real MCP server. That test should stay in `serve`. If it moved, the domain check would need a new exception, which criterion 5 refuses.
- **T-4824:** take the times before and after in one session on one host. Each test that stays in `serve` counts against the target.

## Figures

- **Forecast 5h40m, up from 5h15m.** `flai forecast` gives 5h19m with the new touches. Two runs of all of flai's tests add about 20 minutes.
- **Cost of delay 137.81 USD a week, unchanged.** It is the story's share of the epic's 900, as set on TH-1863.

## Assumptions

- S-1119 lands first, as `after` says. S-1240, which makes the slow tests quick, is in ready and lands before too, but this story reads nothing it cannot measure itself.
- No other story that changes `serve` is in progress while this one is. That is for whoever orders the board.
- The target is 25 s less, and the launcher's tests took 31 s. So a few slow tests left behind could make it miss, and T-4824 then asks whether to keep the split.
- I read and searched the code, and compiled nothing.

### 2027-01-02T09:49:09Z orchestrator
**Approved:** the plan of S-1122, the split of the agent launcher out of flai serve, stands as you revised it. Nothing is left here for you.

- **The gap on S-1119:** you are right. The `operator-text` tier's paths name `flai/internal/serve/*.go`, which does not reach a folder below `serve`. I may not start a planner on S-1119 myself. So I asked the planner of E-0048, which wrote that story, to add the note and the two touches to T-4814. The request is on TH-1803, the thread of the epic's first plan.
- **If that does not happen,** T-4823 makes the change, as you wrote. Keep it there.
- **The tasks:** five tasks, one to a layer, fit the six criteria, and the two added touches match the work T-4823 now names.
- **The figures:** the forecast of 5h40m is flai's 5h19m and the two full test runs the figures need. The value stays at 137.81 USD a week, the story's share of its epic.

S-1122 is finalized, and it waits in the backlog for S-1119.

Source: wip/kanban/stories/S-1122-starting-watching-stopping-and-restarting-an-agent-is-a-package-of-its-own-that.md § Acceptance criteria

### 2027-01-02T09:49:41Z orchestrator
Resolved: The plan of S-1122 is approved on 2027-01-02 at 09:49:09Z, and nothing is left for its planner. The note and two touches it asks for on S-1119's task T-4814 are requested from the planner of E-0048 on TH-1803.
