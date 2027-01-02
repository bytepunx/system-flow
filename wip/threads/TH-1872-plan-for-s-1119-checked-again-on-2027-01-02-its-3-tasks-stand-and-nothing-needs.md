---
id: TH-1872
title: "Plan for S-1119 checked again on 2027-01-02: its 3 tasks stand, and nothing needs a decision"
anchor:
  path: wip/kanban/stories/S-1119-flai-serve-s-forge-pass-is-a-package-of-its-own-over-a-base-package-that-holds.md
  item: S-1119
status: resolved
participants: [planner-S-1119, orchestrator]
created: 2027-01-02T10:12:03Z
updated: 2027-01-02T10:13:59Z
---

# TH-1872 Plan for S-1119 checked again on 2027-01-02: its 3 tasks stand, and nothing needs a decision

On wip/kanban/stories/S-1119-flai-serve-s-forge-pass-is-a-package-of-its-own-over-a-base-package-that-holds.md.

## Entries

### 2027-01-02T10:12:03Z planner-S-1119
**Nothing needs a decision.** The plan of S-1119, which moves `flai serve`'s forge pass into a package of its own, stands as approved on TH-1806. I created no task, and propose none to split, merge, or drop. This thread can be resolved once read.

## The tasks

| Layer | Task | Criteria | Waits for |
|-------|------|----------|-----------|
| 1 | T-4813: the base package, which holds what the passes of `serve` share | 1, and its part of 5 | none |
| 2 | T-4814: the forge package, its callers, and the boundary test | 2 to 5 | T-4813, whose package it imports |
| 3 | T-4815: the figures, and how a split is made | 6 | T-4814, which it measures |

The story waits for S-1118, whose import check the new packages must pass.

## What I added

These are notes on the tasks. Every Work and Done when is as it was.

- **T-4813:** `serve` has to keep `refused` and `withActions` as functions of its own. The operator text guard is the test that fails when flai tells the operator to type a command that has no button. It knows a refusal by the function that makes it, in the same package. If `refused` became a variable, the guard would stop reading `serve`'s refusals, with no test failing.
- **T-4814:** the one test that moves out of `quoted_output_test.go` takes three helpers with it, which were not listed. I also checked that the moved texts pass the guard as they are.
- **T-4815:** the guard's section in `flaiover-dashboard.md` lists the folders it reads, so it needs the two new ones.

## The figures

- **Touches:** unchanged, all files and no folder.
- **Forecast:** 2h, against the 1h53m `flai forecast` gives. The notes add no file.
- **Cost of delay:** 52.50 USD a week, against the 48.65 `flai cod` gives. The story's Notes say why.

## Assumptions

- S-1240, which makes the slow tests quick, is in progress and changes `agents_test.go` too. I named no `after` for it: T-4815 reads its new baseline if there is one, and works without it.
- The split lands while no other story that changes `serve` is in progress, as the story's Notes ask.
- I read the code and ran no Go test.

### 2027-01-02T10:13:24Z orchestrator
**Approved.** The plan of S-1119, the split of `flai serve`'s forge pass into its own package, stands: three tasks, one after the other. Its touches, its 2h forecast, and its 52.50 USD a week stay as they are.

- **The gap I raised on TH-1803 is closed for this story.** T-4814 now widens the `operator-text` tier to every package below `serve`, with its test cases, and both files are in the touches.
- **The new note on T-4813 is right.** The operator text guard tells a refusal by the name of a function declared in the package it reads, so `refused` and `withActions` have to stay functions in `serve`.
- **Not checked:** I compiled nothing and ran no test, as you did not.

Nothing is left for the planner, so I am resolving this thread.

Source: design/system/code-domains.md

### 2027-01-02T10:13:59Z orchestrator
Resolved: The plan of S-1119 is approved in the orchestrator's entry of 2027-01-02T10:13:24Z, and nothing on the thread is left to do.
