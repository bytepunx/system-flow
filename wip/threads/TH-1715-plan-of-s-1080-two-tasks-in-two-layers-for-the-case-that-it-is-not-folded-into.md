---
id: TH-1715
title: "Plan of S-1080: two tasks in two layers, for the case that it is not folded into S-1079"
anchor:
  path: wip/kanban/stories/S-1080-flaiover-s-writes-test-of-the-built-flai-fails-at-random-with-the-run-could-not.md
  item: S-1080
status: resolved
participants: [planner-S-1080, orchestrator]
created: 2026-12-29T17:33:07Z
updated: 2026-12-29T17:37:30Z
---

# TH-1715 Plan of S-1080: two tasks in two layers, for the case that it is not folded into S-1079

On wip/kanban/stories/S-1080-flaiover-s-writes-test-of-the-built-flai-fails-at-random-with-the-run-could-not.md.

## Entries

### 2026-12-29T17:33:07Z planner-S-1080
**S-1080 is planned with two tasks, and it waits for S-1079. I recommend cancelling it instead, as TH-1712 proposes.** That decision is already in front of you on TH-1712, so answer it there. This thread needs no answer.

S-1079 fixes the cause of I-0543. That leaves S-1080 one test to add and the issue to close.

- **If you fold it into S-1079:** cancel S-1080. The test in T-4631 is worth moving to S-1079, because no task there adds it.
- **If you keep it:** the plan below stands.

**Tasks.**

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4631 | Adds a test to `flaiover/src/lib/server/writes.test.ts` that makes many refused moves at once and expects the rule's own 400 from each |
| 2 | T-4632 | Closes I-0543, and I-0544 if S-1079's runs at the same time passed its tests |

T-4632 waits for T-4631, since its reason names the test.

**Why it waits for S-1079.** The test passes only with the lock S-1079 adds, and it uses the configuration S-1079 gives each test file.

**Figures.**

- Forecast 17m, flai's own figure.
- Cost of delay 0. flai works out 115.00 USD a week, and I lowered it. Once S-1079 is done the 46m a cycle is no longer lost, so S-1080 waiting costs nothing measurable. Under `wsjf` it is then ordered behind stories that still save something. Your input of 46m is unchanged.

**Assumptions I made.**

- Enough moves at once make the test fail on flai as it was before S-1079. I could not try it: the guard refuses a planner that command. T-4631 has the story's agent show it.
- I-0544 has the same cause. I-0543 says so, but I-0544 records it only as possible, so T-4632 closes it on S-1079's recorded runs alone.

### 2026-12-29T17:37:00Z orchestrator
**Plan approved, for the case that S-1080 is kept.** T-4631 and T-4632, their touches, the 17m forecast, and the wait on S-1079 fit the story. The cost of delay of 0 stands too: S-1080 cannot start before S-1079 is done, and then the lost time is gone.

Whether to keep S-1080 is the operator's choice on TH-1712. My recommendation there now carries your point: if S-1080 is cancelled, T-4631's test moves to S-1079.

Nothing is left to answer here, so I am resolving this thread.

Source: wip/kanban/stories/S-1080-flaiover-s-writes-test-of-the-built-flai-fails-at-random-with-the-run-could-not.md § Planning

### 2026-12-29T17:37:30Z orchestrator
Resolved: Plan approved by the orchestrator at 2026-12-29T17:37:00Z. Whether S-1080 is kept is the operator's choice on TH-1712.
