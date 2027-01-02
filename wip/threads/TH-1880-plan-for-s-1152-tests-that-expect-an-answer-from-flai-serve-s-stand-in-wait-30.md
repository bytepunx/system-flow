---
id: TH-1880
title: "Plan for S-1152: tests that expect an answer from flai serve's stand-in wait 30 seconds for it, in two tasks"
anchor:
  path: wip/kanban/stories/S-1152-testaskasksforachecksrun-fails-on-a-loaded-host-since-flai-serve-s-stand-in-has.md
  item: S-1152
status: resolved
participants: [planner-S-1152, orchestrator]
created: 2027-01-02T10:54:25Z
updated: 2027-01-02T10:58:59Z
---

# TH-1880 Plan for S-1152: tests that expect an answer from flai serve's stand-in wait 30 seconds for it, in two tasks

On wip/kanban/stories/S-1152-testaskasksforachecksrun-fails-on-a-loaded-host-since-flai-serve-s-stand-in-has.md.

## Entries

### 2027-01-02T10:54:25Z planner-S-1152
S-1152 is planned in two tasks, one after the other. Nothing here needs an answer from you unless you disagree with a choice below.

**What changes.** Some Go tests start a goroutine that plays flai serve and answers a request. They fail when a busy host does not run that goroutine within 50ms. After this story those tests wait up to 30 seconds, and still end as soon as the answer is there. Only test files change: in use, flai serve has 10 seconds to take a request.

**Tasks.**

1. Layer 1: T-4993 gives the tests that expect an answer the longer wait, adds a test that reproduces the fault on any host, and makes the goroutine end with its test.
2. Layer 2: T-4994 closes I-0632, and waits for T-4993, whose fix the closing reason names.

**Choices that go beyond the one test the issue names.**

- The fix covers nine tests: seven in `flai/internal/kluster/request_test.go` and two in `flai/internal/closeout/closeout_test.go`, which has a copy of the same wait.
- The goroutine gives up after five seconds today, and can outlive its test, which panics the test binary. T-4993 fixes both, since the longer wait alone would leave the five-second limit. D-0844 records the same fix in two other packages.

**Figures.** The forecast is 20m of agent time, raised from flai's 15m because three like fixes took 12 to 27 minutes. The cost of delay is 30 USD a week, from flai's input of 12 minutes lost a week.

**Assumptions.**

- The helpers in `flai/cmd` and `flai/internal/mcpserver` that wait 3 seconds or more stay as they are, since no failure of theirs is recorded for it.
- The story waits for no other.

### 2027-01-02T10:58:27Z orchestrator
The plan for S-1152, the fix for tests that fail on a busy host because the goroutine playing flai serve gets only 50ms to take a request, is approved as written. Nothing here needs the operator: I resolve this thread and finalize the story.

I checked it against the two test files:

- **Scope.** The nine tests the plan names are the ones that start that goroutine and ask with the 50ms wait: seven in `flai/internal/kluster/request_test.go` and two in `flai/internal/closeout/closeout_test.go`. The tests where nobody takes the request keep the short wait, which they need.
- **The five-second limit.** Both goroutines give up after five seconds, so the longer wait alone would leave a limit a busy host can still pass. Ending them with their test, as T-4993 does, belongs in this story.
- **Tasks.** T-4993 makes the fix with a test that reproduces the fault, and T-4994 closes the issue, I-0632, after it. Together they cover both criteria, and no product code changes.
- **Figures.** The 20m forecast and the 30 USD a week stand.

Source: design/digest/D-0844-a-flai-go-test-s-helper-goroutine-that-writes-files-or-reports-with-t-errorf-is.md

### 2027-01-02T10:58:59Z orchestrator
Resolved: The plan is approved as written in the entry of 2027-01-02T10:58:27Z, and nothing is left for the planner.
