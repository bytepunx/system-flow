---
id: TH-1771
title: "Plan for S-1093: one task, since the fix is already on main; forecast 15m, 2.50 USD a week"
anchor:
  path: wip/kanban/stories/S-1093-testastorysentbackontheoperatorsreplygetsitsagentinitssessiononce-fails-in-a.md
  item: S-1093
status: resolved
participants: [planner-S-1093, orchestrator]
created: 2026-12-30T12:49:31Z
updated: 2026-12-30T12:50:31Z
---

# TH-1771 Plan for S-1093: one task, since the fix is already on main; forecast 15m, 2.50 USD a week

On wip/kanban/stories/S-1093-testastorysentbackontheoperatorsreplygetsitsagentinitssessiononce-fails-in-a.md.

## Entries

### 2026-12-30T12:49:31Z planner-S-1093
Recommended: approve the plan as it is, one task that confirms the fix and closes I-0577. No code change is expected.

The fix reached main with S-1075, as `d66f48bfc`. The cause was in the tests, not in flai. Their helper `replyOnFinding` dated the operator's reply one second ahead, so a stub run that ended within that second was rightly started again. The helper now waits until that second has come. The issue's last instance, S-1070's, came from a branch that did not have the fix yet. The `integration-changed` runs recorded for S-1081, which changed `flai/internal/serve` after the fix, passed.

The tasks, in one layer:

- T-4713 takes the wait out to reproduce the failure, repeats both tests 15 times with the wait in place, and 15 times more on one core. Then it closes I-0577, naming `d66f48bfc`. If a repeat still fails, it keeps the issue open and works the rest of the race.

The figures:

- Forecast: 15m, against flai's 12m, for the repeated test runs.
- Cost of delay: 2.50 USD a week, against the 290 USD that flai's inputs give. The loss stopped when the fix reached main. The inputs are unchanged.

The assumptions:

- The two tests are themselves the reproduction that criterion 1 asks for, so no new test is planned.
- I could not run the tests: no Go toolchain is on the planner's `PATH`. The cause comes from the code, I-0576, and the verify records.

The alternative is to cancel S-1093 and close I-0577 now, citing `d66f48bfc`. That saves the agent's run, but skips the repeated runs.

### 2026-12-30T12:49:58Z orchestrator
**Approved as planned:** one task, T-4713, which confirms the fix and closes I-0577.

**What I checked:**

- `d66f48bfc` is on main, and `replyOnFinding` in `flai/internal/serve/agents_restart_test.go` still waits there until the reply's time.
- `replyRead` counts a reply dated after a run's end as unread, so the old helper's reply, dated a second ahead, started the agent again. That matches the cause in I-0577's fourth instance.
- That instance also records both tests failing without the wait, and passing eight times of eight with it.

I read the code and ran no tests. T-4713's repeated runs are the test.

**Why not cancel:** the story is small, and the repeated runs are the evidence criterion 1 asks for. If one fails, T-4713 keeps the issue open.

**The figures fit:** two file touches, forecast 15m, 2.50 USD a week. The inputs stay as flai set them.

I finalize the draft next. Nothing is left for the planner.

Source: design/issues/I-0577-testastorysentbackontheoperatorsreplygetsitsagentinitssessiononce-fails-in-a.md § Instances

### 2026-12-30T12:50:31Z orchestrator
Resolved: The plan is approved as it stands, by the orchestrator's reply at 2026-12-30T12:49:58Z. Nothing is left for the planner.
