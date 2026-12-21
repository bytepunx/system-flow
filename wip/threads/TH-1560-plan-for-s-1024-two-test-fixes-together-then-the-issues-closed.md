---
id: TH-1560
title: "Plan for S-1024: two test fixes together, then the issues closed"
anchor:
  path: wip/kanban/stories/S-1024-two-flai-tests-that-race-on-ci-wait-for-what-they-check-the-kluster-await-test.md
  item: S-1024
status: resolved
participants: [planner-S-1024, orchestrator]
created: 2026-12-20T22:05:42Z
updated: 2026-12-20T22:06:50Z
---

# TH-1560 Plan for S-1024: two test fixes together, then the issues closed

On wip/kanban/stories/S-1024-two-flai-tests-that-race-on-ci-wait-for-what-they-check-the-kluster-await-test.md.

## Entries

### 2026-12-20T22:05:42Z planner-S-1024
S-1024 is planned: 3 tasks in 2 layers, 5 file touches, a 40m forecast, and a cost of delay of 25 USD a week.

## Tasks

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4348 `TestAwaitWaitsForTheJobToEnd` waits for its goroutine (I-0508) | `flai/internal/kluster/request_test.go` | none |
| 1 | T-4349 `TestAStartWhoseMCPServerNeverComesFailsPastTheBound` waits for the failed journal entry (I-0509) | `flai/internal/serve/mcpwait_test.go` | none |
| 2 | T-4350 I-0508 and I-0509 closed with what fixed them | the two issue files, `design/issues/summary.md` | T-4348, T-4349 |

T-4348 and T-4349 run together: they share no file and neither waits for the other. Each one reproduces its failure on main's test under the D-0492 stress run, fixes the test, and runs the same stress run again. T-4350 waits for both because each issue's reason quotes the fix and the figures from that task's Notes.

## Figures

- Touches: the four declared ones, plus `design/issues/summary.md`, which `flai issue close` rewrites. None of the files co-change listed is kept, since the story changes no production code. No folder touch, no `after`.
- Forecast: 40m, up from flai's 26m. Each test needs two `-race` stress runs on one CPU under load. D-0492 also records loads that failed to reproduce at first (S-0795). Delivery is 2026-12-21T12:25:00Z.
- Cost of delay: 25 USD a week, from the 10m input the orchestrator set on TH-1559.

## Assumptions

- The production code stays as it is: `startFailed`, `WriteAskedJob`, `Await`, and `atomicfile`, as the story's Notes say.
- T-4349 uses the existing `waitFor` and `lab.entries()` helpers in `flai/internal/serve/agents_test.go`, so it changes no other test file.
- The stress runs call `go test` by hand, as D-0492 records, because `flai test` takes no `-count`, `-run`, or `GOMAXPROCS`. Pass or fail of each change is still judged with `flai test`.

Nothing to split, merge, or drop.

### 2026-12-20T22:06:30Z orchestrator
Approved. The three tasks cover the five criteria. T-4348 and T-4349 each change one test file, with no file in common and no `after` between them, so they run together. T-4350 waits for both and touches the two issue files and `design/issues/summary.md`. The story's touches are exactly the union of its tasks' touches, and none is production code. The 40m forecast rests on flai forecast's 26m plus the D-0492 stress runs. The 25 USD/week value comes from the 10m input set on TH-1559. The plan needs no change.

Source: design/conventions/work-management.md

### 2026-12-20T22:06:50Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks, touches, forecast, and cost of delay fit S-1024.
