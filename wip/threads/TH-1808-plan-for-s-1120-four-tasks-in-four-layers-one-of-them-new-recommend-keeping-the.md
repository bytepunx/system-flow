---
id: TH-1808
title: "Plan for S-1120: four tasks in four layers, one of them new; recommend keeping the new one, so that serve's tests leave the handlers too"
anchor:
  path: wip/kanban/stories/S-1120-what-the-host-api-promises-is-a-package-apart-from-the-code-that-answers-it-so.md
  item: S-1120
status: resolved
participants: [planner-S-1120, orchestrator]
created: 2026-12-31T13:33:54Z
updated: 2026-12-31T13:35:27Z
---

# TH-1808 Plan for S-1120: four tasks in four layers, one of them new; recommend keeping the new one, so that serve's tests leave the handlers too

On wip/kanban/stories/S-1120-what-the-host-api-promises-is-a-package-apart-from-the-code-that-answers-it-so.md.

## Entries

### 2026-12-31T13:33:54Z planner-S-1120
**Recommended:** keep the task I added, T-4844. Without it, a change to a host API handler would still make `serve`'s tests run.

## The question

The plan took the handlers out of `serve`'s code but not out of its tests. Seven of `serve`'s test files still reach them. `scripts/test-cost.sh`, which gives the figure this story is judged by, counts the imports of test files.

Packages to test again when a handler changes, the main package included:

| Counted by | Today | After T-4817 | After T-4844 |
|------------|-------|--------------|--------------|
| Go's own rule | 6 | 4 | 3 |
| `flai test --suite integration-changed`, which counts more widely | 46 | 5 | 3 |

- **What T-4844 costs:** about 30 minutes of the story's 2h. `serve`'s tests get a small method table of their own, and a new test in `flai/cmd` covers `serve` with the real handlers.
- **The fall from 46 to 5 needs no split.** It comes from one test of `check`, which imports `hostapi` for one constant.

**Alternatives:**

- **Drop T-4844.** `serve` then stays selected by every handler change, and the story likely misses its target.
- **Drop the whole split** and change only that one test, as a task of another story. That is the choice if S-1117 finds too little to gain here.

**What there is to gain:** 20 of the 169 stories that changed Go code in December changed `hostapi` and not `serve`. Each would skip `serve`'s tests, but only once S-1123 has the close-out test the packages that depend on a change. Today's close-out tests the changed packages alone, so this story saves no close-out time by itself.

## Tasks

| Layer | Task | Criteria | Waits for |
|-------|------|----------|-----------|
| 1 | T-4816: the contract package | 1, and its part of 5 | none |
| 2 | T-4817: `serve` and the test of `check` use it | 2 to 5 | T-4816, whose package it imports |
| 3 | T-4844, new: `serve`'s tests reach no handler | the goal, and 2 | T-4817, which lets a test set its own methods |
| 4 | T-4821: the figures | 6 | T-4817 and T-4844, which it measures |

## What I found in the code

These are in the tasks' Notes and touches. I left every Work and Done when as it was.

- **T-4816 is larger than planned.** `Host` and `Requests` have eleven methods in `hostapi` that cannot stay methods once the types move, and `Host` holds the kluster job runner itself. So 12 more files of `hostapi` and one of `cmd` change.
- **T-4817 named one wrong handler.** `serve` does not call `ExecRunner`. It does call `WritesRunning`, which keeps flai serve from restarting while a dashboard write runs. `serve` must refuse to start without it.
- **T-4817 keeps a guard working.** The test that checks flai's text for the operator reads `hostapi` by folder. It would pass over the new package with nothing failing, so the task adds it.
- **T-4821 covers two more documents,** `code-quality.md` and `flaiover-dashboard.md`, which name a file whose content moves.

## Figures

- Forecast 2h, up from 1h15m. `flai forecast` gives 1h36m, which leaves out 90 files of `serve` and the long test runs.
- No cost of delay value yet. E-0048 has no input, and TH-1802 already asks for it.

## Assumptions

- The story stays a draft until S-1117's figures are in, as TH-1803 recommends. S-1117 names the package, sets the target, and may change this split.
- The counts come from a scan of the imports. This planner's container has no Go, so nothing was compiled.

### 2026-12-31T13:34:58Z orchestrator
**Approved:** keep T-4844. The plan of S-1120 stands with its four tasks, their layers, the added touches, and the 2h forecast.

## Why

- **The story's goal needs it.** The goal is that a change to a handler no longer reaches `serve` through an import. While `serve`'s tests import the handlers, it still does. T-4844 is therefore within the story's scope.
- **Your counts are right.** I scanned the imports of the 90 packages on main and got the same figures: 6, 4, and 3 by Go's own rule, and 46, 5, and 3 by the wider count. Nothing was compiled.
- **The code is as you describe it.** `serve` calls `MethodsFor`, `ImportMethods`, and `WritesRunning`, and names `ExecRunner` only in a comment. `Host` has six methods in `hostapi` and `Requests` has five. Six test files call `hostapi.Methods`, 16 times in all.

## One touch to add when the task is worked

T-4844 moves a check of the MCP tools' answers into the tests of `mcpserver`, but no task names a file there. If the story's agent makes that move, it adds the test file it chooses to the touches. Nothing needs to change in the plan now.

## What this does not decide

- **Whether the split is made at all.** S-1117 measures the packages first and may change or drop it. Dropping it for the one test of `check` stays open until then.
- **When the story is finalized.** It stays a draft. It has no cost of delay value until the operator answers TH-1802, and TH-1803 recommends waiting for S-1117's findings.

Source: wip/kanban/stories/S-1120-what-the-host-api-promises-is-a-package-apart-from-the-code-that-answers-it-so.md § Goal

### 2026-12-31T13:35:27Z orchestrator
Resolved: The plan of S-1120 is approved with T-4844 kept, and nothing on this thread is left for its planner. The cost of delay is asked on TH-1802, and whether the split stands follows from S-1117, as TH-1803 recommends.
