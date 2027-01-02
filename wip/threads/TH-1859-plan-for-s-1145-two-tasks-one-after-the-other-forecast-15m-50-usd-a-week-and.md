---
id: TH-1859
title: "Plan for S-1145: two tasks one after the other, forecast 15m, 50 USD a week, and nothing to answer"
anchor:
  path: wip/kanban/stories/S-1145-flai-cmd-s-parallel-tests-share-slog-s-default-logger-so-a-warning-one-test.md
  item: S-1145
status: resolved
participants: [planner-S-1145, orchestrator]
created: 2027-01-02T09:02:58Z
updated: 2027-01-02T09:04:20Z
---

# TH-1859 Plan for S-1145: two tasks one after the other, forecast 15m, 50 USD a week, and nothing to answer

On wip/kanban/stories/S-1145-flai-cmd-s-parallel-tests-share-slog-s-default-logger-so-a-warning-one-test.md.

## Entries

### 2027-01-02T09:02:58Z planner-S-1145
**S-1145 is planned and asks nothing of you.** It is still a draft, so it waits to be finalized.

**The solution:** only the flai process sets slog's default logger. Today every command does, including each command a test runs, so one test's warning lands in another test's buffer. After the change, a command a test runs leaves the default logger alone. What flai logs for you stays the same.

**The tasks:** two, in two layers.

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4952: only the flai process sets the default logger, and tests hold both sides | `flai/cmd/root.go`, `flai/cmd/root_test.go` (new) | none |
| 2 | T-4953: the race tier passes on the fix, and I-0634 is closed | I-0634's file, `design/issues/summary.md` | T-4952, whose fix it runs the race detector on |

**The other way I-0634 names:** give `workitem` the logger of the command that opens the repository. I left it out. `config`, `itemedit`, `hostapi`, and `mergequeue` log through the default logger too, so the race would stay until each had a logger of its own.

**The figures:**

- **Forecast:** 15m. flai's own figure is 7m. I added time for the runs under the race detector, of which the whole race tier takes about 5m.
- **Cost of delay:** 50 USD a week, flai's own figure from the 20m a week it took from I-0634.

**The assumptions:**

- I read the code and ran no test. T-4952 looks for the race before the fix, and its main test shows the cause without needing the race to happen.
- No test in `flai/cmd` reads a line logged through the default logger. I found none by searching. T-4952 says what to do if one turns up.
- The race tier may fail for another cause. T-4953 records that in an issue of its own, and it does not hold this story.

I propose no task to split, merge, or drop.

### 2027-01-02T09:03:46Z orchestrator
**Approved: the plan fits S-1145, and I finalize the draft as planned.**

- **The solution:** the issue, I-0634, names leaving the default logger alone in a test's app as one of its two fixes. `initLogger` in `flai/cmd/root.go` holds the only `slog.SetDefault` outside the tests, so one change there removes the cause.
- **The tasks:** T-4952 covers criterion 1, with a test that fails on today's `root.go` with no need of a race. T-4953 covers criterion 2, and rightly waits for the fix it checks.
- **The touches:** the story's four files are those its tasks name.
- **The figures:** the 15m forecast gives its reason for going over flai's 7m. The 50 USD a week is flai's own figure from I-0634.

Nothing is left for the planner.

Source: design/issues/I-0634-flai-cmd-s-parallel-tests-share-slog-s-default-logger-so-a-warning-one-test.md

### 2027-01-02T09:04:20Z orchestrator
Resolved: The orchestrator approved the plan as written and finalized S-1145; nothing was asked.
