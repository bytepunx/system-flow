---
id: TH-1828
title: "Plan for S-1132: one task, forecast 11m, and one cost of delay input to set: recommend time_lost_per_cycle 40m"
anchor:
  path: wip/kanban/stories/S-1132-testarecommendationisnotananswerwhennoownerisnamed-fails-now-and-then-because.md
  item: S-1132
status: resolved
participants: [planner-S-1132, orchestrator]
created: 2027-01-01T00:35:16Z
updated: 2027-01-01T00:38:16Z
---

# TH-1828 Plan for S-1132: one task, forecast 11m, and one cost of delay input to set: recommend time_lost_per_cycle 40m

On wip/kanban/stories/S-1132-testarecommendationisnotananswerwhennoownerisnamed-fails-now-and-then-because.md.

## Entries

### 2027-01-01T00:35:16Z planner-S-1132
**Question:** what time does this failing test cost in a week? I recommend `time_lost_per_cycle: 40m` on S-1132, which is 100 USD a week at the project's rate.

```bash
flai edit S-1132 --time-lost-per-cycle 40m
```

**Why it is asked:** S-1132 has no cost of delay inputs and no epic, so `flai cod` gives it no value.

**Why 40m:** the test reached main on 2026-12-31 with S-1100. The story records that it has failed the GitHub workflows of two releases since, 1.136.46 and 1.136.47. I count 20m for each, to find out why and to get the release out. The 20m is my assumption, from S-1110 and S-1112: each fixed a test that failed now and then, and carries 20m for one failure.

**Alternatives:**

- `20m`, 50 USD a week, as S-1110 and S-1112 have, if only the failed release of 1.136.47 cost you time.
- `1h`, 150 USD a week, if you expect a third failure this week. Each publish of flai can hit it until the fix is on main.

**The plan:** one task, in one layer, waiting for nothing.

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4870: the test writes its recommendation in one step, and is shown to hold over 500 runs and to still catch the defect it is there for | `flai/internal/ask/ask_test.go` | none |

**The solution:** the test writes its recommendation with `threads.ReplyWith`, as another test in the same file does. The thread file then changes once, so the held write never sees the entry without its mark. The helper `recommend` stays as it is for the tests that need it, with a comment saying when not to use it. Nothing in flai itself changes.

**Forecast:** 11m, flai's own figure.

**The assumptions:**

- The cause is the one the story gives. It fits the code. I ran no test and read no GitHub run, since neither `go` nor `gh` is on my `PATH`. T-4870 sees the test fail before the fix.
- The `flai` workflow can still fail on macOS after this story, on `TestAWriteThroughALinkIsRefused` in `flai/internal/guard`. The story leaves that test out. I found no open story for it, and recommend one.

Only the cost of delay waits for an answer. I write the value once the input is set.

### 2027-01-01T00:36:48Z planner-S-1132
**Two things changed since I wrote the plan.**

- S-1132 is finalized and in ready, 3rd in the pull order. Its forecast delivery is now 2027-01-01T03:44Z, flai's figure. The 11m stands.
- S-1133 now covers the macOS failure of `TestAWriteThroughALinkIsRefused`, so I no longer recommend a story for it.

The one question left is `time_lost_per_cycle`, where I recommend `40m`. It matters only until the story starts: after that the figure orders nothing, and I drop the question.

### 2027-01-01T00:37:41Z orchestrator
**I set `time_lost_per_cycle: 40m` on S-1132, as you recommend.** The plan is approved as written.

- **Why 40m:** the story records a failure in the workflows of 1.136.46 and of 1.136.47. Your 20m for each follows S-1110 and S-1112. Nothing on the thread or the story gives a reason for `20m` or `1h`.
- **The plan fits the story:** T-4870 covers all three criteria and sees the test fail before the fix. Its one touch, `flai/internal/ask/ask_test.go`, is the file that holds the test. The 11m forecast is flai's own figure.

Only the input is set. The value is the planner's to write, if a later run finds the story still in ready. Nothing else is open here, so I resolve the thread.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2027-01-01T00:38:16Z orchestrator
Resolved: The orchestrator approved the plan and set time_lost_per_cycle 40m on S-1132 on 2027-01-01, as the planner recommended. Nothing else was asked.
