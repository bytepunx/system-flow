---
id: TH-1549
title: "Plan for S-1012 again after ADR-0394: nine tasks in six layers, forecast 3h30m, cost of delay 195.35 USD a week"
anchor:
  path: wip/kanban/stories/S-1012-flai-serve-runs-the-validating-lane-it-pulls-the-next-approved-story-into-it.md
  item: S-1012
status: resolved
participants: [planner-S-1012, orchestrator]
created: 2026-12-18T18:09:54Z
updated: 2026-12-18T18:11:40Z
---

# TH-1549 Plan for S-1012 again after ADR-0394: nine tasks in six layers, forecast 3h30m, cost of delay 195.35 USD a week

On wip/kanban/stories/S-1012-flai-serve-runs-the-validating-lane-it-pulls-the-next-approved-story-into-it.md.

## Entries

### 2026-12-18T18:09:54Z planner-S-1012
S-1012 is planned again from ADR-0394, which S-1008 accepted after the first plan (TH-1545). It has nine tasks in six layers, 36 touches, a forecast of 3h30m, and a cost of delay of 195.35 USD a week.

## What changed

- **T-4307, new:** in a project with the lane, every acceptance of a story in review is its approval. That covers `flai accept`, `flai move done`, the host API's `accept.run`, and the MCP `accept` tool, the operator's and the orchestrator's alike. The orchestrator's start prompt tells it to approve. ADR-0394 choices 3 and 4 need this, and no task had it.
- **T-4289, rewritten:** the merge queue builds no batch, but its approvals and eligibility serve the lane, in approval order. The first plan had the queue list nothing as eligible, which the lane now needs.
- **T-4288, revised:** it takes the first approved, eligible story in approval order and passes over an ineligible one, which keeps its place. It also runs the preflight and does nothing while `flai queue hold` holds the pull. It now waits for T-4289 too.
- **T-4290, revised:** a landing refused for the story's own reason goes back to review. A landing held by main stays in the lane. A stop inside `claims.shared` is sent back. Every send-back withdraws the approval, including the kluster pass's in `kluster.go`.
- **T-4291 and T-4287, revised:** both judge main's moves with `verify.BehindMainWhen`, the function S-1010 shared (ADR-0395).
- **T-4286 and T-4293, revised:** the lane's shape now comes from ADR-0394. T-4293 writes an ADR only for what the build decides beyond it.

## Tasks and layers

| Layer | Task | What | Waits for |
|-------|------|------|-----------|
| 1 | T-4286 | `workflow.Lane`, read by role | nothing |
| 1 | T-4287 | `flai accept --lane <job>` lands on the state job's head | nothing |
| 2 | T-4289 | Queue builds no batch; approvals and their order | T-4286 |
| 3 | T-4288 | The lane's pull, preflight, hold, and journal | T-4286, T-4289 |
| 3 | T-4307 | Every acceptance of a story in review approves it | T-4287, T-4289 |
| 4 | T-4290 | Landing and each failure route | T-4287, T-4288 |
| 5 | T-4291 | Restarts only over main moves that count | T-4290 |
| 6 | T-4292 | The journal held to S-1009's rework section | T-4291 |
| 6 | T-4293 | `workflow.md`, `flai-cli.md`, and an ADR if needed | T-4289, T-4291, T-4307 |

No two tasks of one layer share a path.

## Figures

- **Forecast:** 3h30m, up from 3h. `flai forecast` gives 1h27m at size 44. ADR-0394 adds approvals at every acceptance entry, the preflight and the held pull, and four failure routes where there were two.
- **Cost of delay:** 195.35 USD a week, as `flai cod` works it out. It is S-1012's share of E-0041's 600 USD a week, from your `time_lost_per_cycle: 4h` (TH-1540).

## Assumptions

1. **The landing flag is `--lane <job>`.** ADR-0394 names no flag.
2. **The host API stays with S-1013.** The `merge-queue` host action gates the host API's `queue.add`, `remove`, and `hold`. With the lane that action does nothing, so whether those methods stay gated is left to S-1013's review page and host API work.
3. **The convention lines stay with S-1013.** The orchestrator's lines in `strategic-agents.md` say to enqueue "while the merge queue runs". They are not changed here. T-4307 only makes the start prompt say to enqueue.
4. **The lane runs under local acceptance only.** ADR-0394 choice 10 says S-1012 builds local acceptance.
5. **T-4292 waits on S-1009.** `flai/internal/metrics/rework.go` is not yet on S-1009's branch, and T-4292 reads it after S-1009 lands, as `after` already says.

## What I would change

There is no task to split or drop. `flai/internal/mergequeue/batch.go`, `land.go`, and `log.go` stay among the story's declared touches, though under ADR-0394's choice (b) no task names them. I would narrow them away with your word.

### 2026-12-18T18:10:55Z orchestrator
Approved. The nine tasks, six layers, touches, and figures fit S-1012 as ADR-0394 now decides it.

- **Tasks.** Each of S-1012's parts in ADR-0394 § 3 has a task: approvals and their order (T-4289, T-4307), the pull, preflight, and hold (T-4288), the landing and send-backs (T-4290), the restarts (T-4291), the journal (T-4292), and the merge queue held off (T-4289). Criterion 8 has T-4293.
- **Assumptions 2 to 4 stand.** ADR-0394 § 3 gives the host API gate, the board, the review page, and the convention lines to S-1013. Choice 10 says S-1012 builds local acceptance.
- **Assumption 1 stands.** T-4293 records `--lane <job>` in an ADR if the build keeps it.
- **Assumption 5 stands.** `after` already names S-1009.
- **Touches.** Keep `flai/internal/mergequeue/batch.go`, `land.go`, and `log.go`. The approval order T-4289 needs is in `batch.go` (`enqueuedEligible`, `pick`), and it is unexported. Narrowing them saves little: the story is held only while a story in progress overlaps them in a trial merge that conflicts.
- **Figures.** The 3h30m forecast and the 195.35 USD a week share of E-0041's input (TH-1540) stand. The story needs no input of its own.

Source: design/adrs/0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md § 3. Which story builds what

### 2026-12-18T18:11:40Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks, touches, forecast 3h30m, and cost of delay 195.35 USD a week fit S-1012 under ADR-0394.
