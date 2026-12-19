---
id: S-1012
type: story
nature: feature
title: "flai serve runs the validating lane: it pulls the next approved story into it within its limit, rebases and verifies it once, and lands it on a pass"
status: done
parent: E-0041
owner: alex
created: 2026-12-17T21:57:16Z
updated: 2026-12-19T01:36:33Z
transitions:
  - to: ready
    at: 2026-12-18T18:01:28Z
    by: alex
  - to: in-progress
    at: 2026-12-18T20:05:35Z
    by: agent-S-1012
  - to: review
    at: 2026-12-19T01:34:41Z
    by: agent-S-1012
  - to: done
    at: 2026-12-19T01:36:33Z
    by: orchestrator
tags: [cli]
topics: [workflow, merge-queue, acceptance, metrics]
touches: [flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/mergequeue/batch.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/land.go, flai/internal/mergequeue/log.go, flai/internal/workflow/testdata, design/system/workflow.md, design/system/flai-cli.md, design/adrs, design/adrs/README.md, flai/internal/workflow/lane.go, flai/internal/workflow/lane_test.go, flai/internal/workflow/testdata/validating-board.md, flai/internal/serve/lane.go, flai/internal/serve/lane_test.go, flai/internal/serve/lane_rework_test.go, flai/internal/serve/verifyjob.go, flai/internal/mergequeue/eligible_test.go, flai/cmd/accept.go, flai/cmd/accept_lane_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, flai/internal/mergequeue/state.go, flai/internal/mergequeue/state_test.go, flai/internal/serve/kluster.go, flai/cmd/accept_approve_test.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_test.go, flai/cmd/accept_resolve.go, flai/internal/preview/orchestrator.go, flai/cmd/verify.go, flai/internal/hostapi/reads.go, flai/internal/mergequeue/preflight.go, flai/internal/serve/autoresolve.go, flai/internal/serve/orchestrate_hold.go, flai/internal/workitem/board.go, flai/internal/workitem/boardview_test.go, flai/cmd/move.go, flai/internal/mcpserver/queue.go, flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, flai/internal/closeout/closeout.go, flai/internal/serve/lane_restart.go, flai/internal/serve/lane_restart_test.go, flai/internal/verify/behindmain.go]
after: [S-1008, S-1009, S-1011]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 19785
  priced_by: harness
  turns:
    - day: 2026-12-18
      ceremony: 5
      hand_edits: 1
      work: 84
    - day: 2026-12-19
      ceremony: 4
      hand_edits: 2
      work: 27
  subagents:
    - type: general-purpose
      runs: 9
      calls: 560
      cost: 63.3932
      last: 2026-12-19T00:43:53Z
  models:
    - model: claude-opus-5-5
      input: 3510
      output: 608993
      cache_read: 107403886
      cache_write: 8794118
      cost: 80.4404
  strategic:
    - kind: planner
      seconds: 1506
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 110
          output: 54236
          cache_read: 5462232
          cache_write: 327008
          cost: 0.4531
        - model: claude-opus-5-5
          input: 228
          output: 89175
          cache_read: 31169200
          cache_write: 651102
          cost: 13.227
    - kind: orchestrator
      seconds: 254
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 108
          output: 744
          cache_read: 3979947
          cache_write: 526361
          cost: 1.6533
        - model: claude-sonnet-5-5
          input: 4
          output: 28
          cache_read: 13993
          cache_write: 40007
          cost: 0.0456
cost_of_delay:
  value: 195.35
  by: planner-S-1012
  at: 2026-12-18T18:09:31Z
forecast:
  duration: 3h30m
  delivery: 2026-12-19T00:02:00Z
  basis: "Its own forecast of 3h30m; 1st in the pull order with an in-progress limit of 2, with nothing ahead of it."
  by: flai
  at: 2026-12-18T20:05:05Z
finalized:
  by: alex
  at: 2026-12-18T18:01:24Z
---
# S-1012 flai serve runs the validating lane: it pulls the next approved story into it within its limit, rebases and verifies it once, and lands it on a pass

## Goal

Getting a story onto main is one step at a time, run by flai serve with no model, as S-1008's ADR decides. When the validating lane has room, flai serve takes the next approved story from review, in the order the ADR gives, and moves it into the lane. It rebases the branch onto main, runs the state's `runs` (its suites and the cluster's steps), and lands the story when they pass, as the orchestrator's or the operator's acceptance would. Nothing else lands while the lane is full, so the story it validates is never overtaken.

## Acceptance criteria

- [x] With a workflow file whose acceptance leaves from a `validating` state with `limit: true`, flai serve moves an approved story from review into it only while the lane is under its limit, by the ADR's order, and records who approved it as who accepts it.
- [x] Entering the lane runs its state job once (S-0810): the rebase, then the suites, then the cluster's steps. A pass lands the story through `flai accept`, as the merge queue's landing does (ADR-0176), with no further `verify_behind_main` wait, since the job verified it over the main it lands on.
- [x] While a story validates, main moving by commits that change only `wip/`, or only `design/digest/`, `design/analysis/`, or `design/issues/` paths the branch does not change, or only paths that do not overlap the story's change set, does not restart the job, and the landing goes on over them (ADR-0282, ADR-0303). Any other move of main restarts the job at the new head, and that restart is journalled as a revalidation.
- [x] A rebase that stops, a suite that fails, and a kluster failure send the story back to in-progress along the lane's `send-back` transition, with a reason and a thread naming the cause, the step, and the log, as today's send-backs do; the lane's room frees at once for the next story. A stop only inside the shared paths does as the ADR decides.
- [x] Every event the lane makes (entered, job started, restarted with why, landed, sent back with cause) is journalled in a form S-1009's `rework` section reads, and a test holds the two together.
- [x] How this relates to the merge queue is as the ADR decides: either the lane runs on the merge queue's code with a batch size equal to its limit, or the queue is held off for a project whose workflow has the lane. Never two mechanisms landing at once.
- [x] A project with no lane in its workflow file behaves as before; the existing serve and merge-queue tests pass unchanged.
- [x] `design/system/workflow.md` and `design/system/flai-cli.md` describe the lane's pass.

## Tasks
- T-4286 The workflow reads the validating lane by its role: the limited waiting state the acceptance leaves from, its runs, and where a story is approved
- T-4287 flai accept lands a story the lane verified, taking the state job's rebased head in place of --verified and waiting for no verify_behind_main
- T-4288 flai serve pulls the first approved, eligible story from review into the lane while it is under its limit and its pull is not held, and records who approved it
- T-4289 In a project whose workflow has the lane, the merge queue builds no batch and its approvals and eligibility serve the lane, in approval order
- T-4290 The lane's state job lands the story on a pass, and every failure goes where ADR-0394 choice 7 says, withdrawing the approval and freeing the lane at once
- T-4291 A lane's state job goes on over main's moves that cannot affect the story, and restarts at main's new head on any other, journalled as a revalidation
- T-4292 A test holds the lane's journal and S-1009's rework section together: every lane event counts where the section says it does
- T-4293 workflow.md and flai-cli.md describe the validating lane's pass as built, and an ADR records what the build decided beyond ADR-0394
- T-4307 In a project whose workflow has the lane, every acceptance of a story in review is its approval, the operator's and the orchestrator's alike, and the orchestrator is told to approve

## Notes

- The merge queue already holds most of the parts: eligibility (`eligible.go`), the rebase in order (`batch.go`), landing over `wip`-only commits (`land.go`, ADR-0282), and an event log (`log.go`). The state job (`statejob.go`, S-0810) already runs a state's `runs` on entry and sends back on a failure. This story joins them under the lane's limit.
- `after`: S-1011, which makes every pass read the lane by its role, so that stories waiting in review are not rebased meanwhile.

### Planning

Written by planner-S-1012 on 2026-12-18, again after S-1008's ADR-0394 was accepted. The first plan is on TH-1545; this one is on a new thread on S-1012.

What ADR-0394 decided for this story:

- **Approvals (choice 3, b2).** An approval is the merge queue's enqueue, `mergequeue.Enqueued` in `.flai-cache/merge-queue/state.json`, with who, when, and for the orchestrator the verified commit and the evidence. The operator approves with `flai accept`, `flai move <story> done`, the board's accept, the review page, or `flai queue add`, and withdraws with `flai queue remove`. A send-back withdraws it.
- **Who approves (choice 4).** The operator, always. The orchestrator under `accept_reviews`, on ADR-0093's conditions. A story that changes `design/workflows/board.md` is approved by the operator alone, and the lane lands it as theirs.
- **The merge queue (choice 5, b).** The lane runs on the state job, one job per story, and builds no batch. It reuses the queue's approvals, eligibility, preflight (ADR-0234), and dirty-main handling. While the workflow has the lane, the queue builds no batch, and the `merge-queue` host action, `batch_max`, and `coalesce` do nothing. `flai queue hold` holds the lane's pull.
- **Restarts (choice 6).** Judged by the gate's own function, `verify.BehindMainWhen` (`flai/internal/verify/behindmain.go`), which S-1010 shared with the auto-resolve trigger (ADR-0395). The commit the job was verified over does not move with each look.
- **Failures (choice 7).** A stop inside `claims.shared` is sent back like any conflict (a). A landing refused for the story's own reason goes back to review with its approval withdrawn. A landing held by the main checkout holds the lane with the operator's thread.
- **Order (choice 9).** First approved first, then entry into review, then ID. An approved story that is not eligible at its turn is passed over and keeps its place.

What the code holds today, read on 2026-12-18:

- The state job (`flai/internal/serve/statejob.go`) starts once per entry into a state whose `runs` name something. A pass leaves the story where it is. A failure sends back through `Flow().SendBack` and `sendback.StateJobTitle`, and does not dequeue. Neither does the kluster pass's send-back (`(*klusterPass).sendBack`, `kluster.go`). It never looks at main.
- `flai accept` enqueues in place of landing only while the queue batches (`queuesInstead`, `cmd/accept.go`; `queueBatches`, `cmd/verify.go`). `flai move <story> done`, the host API's `accept.run`, and the MCP `accept` tool all reach `acceptItem`.
- `mergequeue.AddWith` refuses a story that does not await the acceptance. Once S-1011 reads the acceptance's state by role, a story in review in a lane project does not, so the approval needs the state before the lane.
- `mergequeue.Compute` sorts `Eligible` by entry into review; the enqueue order (`enqueuedEligible`, `pick` in `batch.go`) is unexported.
- The orchestrator's start prompt says whether to enqueue from `queueBatches` in `flai/internal/serve/orchestrate.go`.
- S-1011's fixture, `validating-board.md`, is on its branch: `validating` of the `waiting` kind with `limit: true` and `runs: {kluster: [deploy, checks]}`, the move from review, the send-backs, and the move back to review.
- `flai/internal/metrics/rework.go` is not yet on S-1009's branch; T-4292 reads it once S-1009 lands.

Touches:

| Touch | Source | Why |
|-------|--------|-----|
| `flai/internal/serve/statejob.go`, `statejob_test.go` | declared | Land on a pass, route each failure, and restart only over main moves that count (T-4290, T-4291). |
| `flai/internal/serve/mergequeue.go`, `mergequeue_test.go` | declared | The queue builds no batch for a project with the lane (T-4289). |
| `flai/internal/mergequeue/eligible.go`, `eligible_test.go` | declared, layout | `Batches` false with the lane; approval in the state before the lane; the approval order (T-4289). |
| `flai/internal/mergequeue/batch.go`, `land.go`, `log.go` | declared | Kept as declared. ADR-0394 chose (b), so no task names them; a task widens to one only to export a helper. |
| `flai/internal/mergequeue/state.go`, `state_test.go` | design | `AddWith` keeps an approval of a story in the state before the lane (T-4289). |
| `flai/internal/workflow/runs.go` | declared | The lane state's `runs` read for a file with suite keys (T-4286). |
| `flai/internal/workflow/testdata` | declared | Kept as a folder, as declared. Its one task names `testdata/validating-board.md`, and the story's claim replaces the folder with it (ADR-0096). |
| `flai/internal/workflow/testdata/validating-board.md` | layout | S-1011 writes it; T-4286 adds the lane's suites if missing. |
| `flai/internal/workflow/lane.go`, `lane_test.go` | layout | The lane read by role (T-4286). |
| `flai/internal/serve/lane.go`, `lane_test.go` | layout | The lane's pull, its order, its preflight, its hold, and its journal (T-4288). |
| `flai/internal/serve/verifyjob.go` | layout | `look` calls the lane's pull beside `lookStates` (T-4288). |
| `flai/internal/serve/kluster.go`, `kluster_test.go` | design | The kluster pass's send-back withdraws the approval and is journalled with cause `kluster` (T-4290). |
| `flai/internal/serve/orchestrate.go`, `orchestrate_test.go` | design | The orchestrator's start prompt tells it to approve with `queue_add` in a lane project (T-4307). |
| `flai/internal/serve/lane_rework_test.go` | layout | Criterion 5's test (T-4292). |
| `flai/cmd/accept.go`, `accept_lane_test.go` | layout | The `--lane` landing option (T-4287). |
| `flai/cmd/accept_approve_test.go` | design | Every acceptance of a story in review is its approval (T-4307). |
| `flai/internal/preview/accept.go`, `accept_test.go` | layout | The preview takes the job's verification and lists no `verify_behind_main` (T-4287). |
| `docs/users/flai.md` | co-change, 45% | The `flai accept` option and the approval, each in its own sentence. |
| `docs/users/flai-reference.md` | co-change, 14% | Generated from the commands' help; `TestReferenceIsCurrent` fails when it lags. |
| `docs/operators/settings.md` | co-change, 11% | Its flag index; `TestFlagIndexIsCurrent` fails on a new flag with no row. |
| `design/system/workflow.md` | declared | Criterion 8: a subsection `#### How flai serve runs the lane` under S-1008's `### The validating lane (E-0041)`, which has none. This story writes only that subsection. |
| `design/system/flai-cli.md` | declared | Criterion 8: `### The validating lane pass` after § The merge queue pass. |
| `design/adrs` | declared | Kept as a folder: T-4293 writes an ADR only for what the build decides beyond ADR-0394, such as `--lane` in place of `--batch`, and `flai adr new` names its file then. |
| `design/adrs/README.md` | layout | `flai adr new` and `flai adr accept` write the index again. |

Left out of `flai touches suggest`'s list: `docs/operators/index.md` (13%), `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md` (the board and review page are S-1013's), `template/CHANGELOG.md` (the template's board is S-1013's), `design/system/strategic-agents.md`, `design/conventions/work-management.md`, and their template copies (the conventions' lane rules are S-1013's by ADR-0394 § 3), `design/system/project-manifest.md` and `flai/internal/manifest` (no manifest key changes: the lane has no host action or key of its own), and `design/system/metrics.md` (S-1009's). `flai/internal/hostapi` is left out too: the review page's approval and the host API's `queue.*` gate on the `merge-queue` host action are S-1013's.

`after`:

- S-1008: this story reads its ADR-0394, which decides the approval, its order, the merge queue's fate, the restarts, and where each failure goes (criteria 1, 3, 4, 6). It is done.
- S-1009: criterion 5's test reads its `rework` section, `flai/internal/metrics/rework.go`, over the lane's journal.
- S-1011: this story reads its fixture, `flai/internal/workflow/testdata/validating-board.md`, and its role helpers in `review.go`, and relies on its passes reading the acceptance's state by role, so stories waiting in review are not rebased.
- S-1010 is done, so it is not named. T-4291 and T-4287 read its `verify.BehindMainWhen` on main.

Tasks, in six layers:

1. T-4286 (the lane read by role) and T-4287 (the `flai accept --lane` landing) wait for nothing and share no path.
2. T-4289 (the queue builds no batch; approvals and their order) reads T-4286's `workflow.Lane`.
3. T-4288 (the lane's pull) reads T-4286 and T-4289's order. T-4307 (every acceptance of a story in review approves it) changes `cmd/accept.go` after T-4287 and calls T-4289's `AddWith`. The two share no path.
4. T-4290 (landing and failures) runs T-4287's option and reads the approver T-4288 records.
5. T-4291 (restarts) changes `statejob.go` after T-4290.
6. T-4292 (the journal held to S-1009's section) waits for T-4291, the last task that writes a lane event. T-4293 (the documents) waits for T-4289, T-4291, and T-4307, the last that change behaviour. The two share no path.

Figures:

- Forecast: 3h30m, raised from `flai forecast`'s 1h27m (117 s per unit of size over 184 done feature stories, size 44: 8 criteria, 36 touches). It was 3h; ADR-0394 adds approvals at every acceptance entry (T-4307), the preflight and the held pull, and four failure routes where there were two. Nine tasks run in six layers across five packages. The close-out of a `flai/` change runs `integration` and `smoke`, about 13 minutes. Delivery is `flai forecast`'s 2026-12-18T21:56Z plus the 2h03m added.
- Cost of delay: 195.35 USD a week, as `flai cod S-1012` works it out. It is S-1012's share of E-0041's 600 USD a week, from the operator's `time_lost_per_cycle: 4h` on the epic (TH-1540), by its 3h30m of the 10h45m forecast over the epic's five open stories without inputs. It stands: the share follows the forecast, and the story has no input of its own.

### Accepted by the orchestrator

- Verified: d53cd292ef5bf6efc9007066056cb40228a49389
- At: 2026-12-19T01:36:33Z

Verdict: pass — all 8 criteria are met in the diff, and the close-out passed at the current head d53cd29.
- 1: flai/internal/workflow/lane.go, flai/internal/workflow/lane_test.go, flai/internal/workflow/testdata/validating-board.md, flai/internal/serve/lane.go, flai/internal/serve/lane_test.go, flai/internal/serve/verifyjob.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/mergequeue/state.go, flai/internal/mergequeue/state_test.go, flai/cmd/accept.go, flai/cmd/accept_approve_test.go, flai/internal/serve/orchestrate.go, flai/internal/mcpserver/queue.go
- 2: flai/cmd/accept.go, flai/cmd/accept_lane_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/statejob.go
- 3: flai/internal/serve/lane_restart.go, flai/internal/serve/lane_restart_test.go, flai/internal/verify/behindmain.go, flai/internal/closeout/closeout.go, flai/internal/serve/statejob.go
- 4: flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/statejob.go, flai/internal/serve/kluster.go, flai/internal/mergequeue/land.go
- 5: flai/internal/serve/lane_rework_test.go, flai/internal/serve/lane.go, flai/internal/serve/lane_land.go, flai/internal/serve/lane_restart.go
- 6: flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/preflight.go, flai/internal/serve/autoresolve.go, flai/internal/serve/orchestrate_hold.go, design/adrs/0397-flai-serve-lands-a-story-from-the-validating-lane-with-flai-accept-lane-on-its.md
- 7: flai/internal/serve/mergequeue_test.go, flai/internal/workitem/board.go, flai/internal/workitem/boardview_test.go, flai/cmd/verify.go, flai/internal/hostapi/reads.go
- 8: design/system/workflow.md, design/system/flai-cli.md, design/adrs/README.md, design/adrs/0397-flai-serve-lands-a-story-from-the-validating-lane-with-flai-accept-lane-on-its.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md
