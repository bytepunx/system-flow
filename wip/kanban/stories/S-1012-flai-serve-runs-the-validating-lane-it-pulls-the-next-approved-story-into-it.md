---
id: S-1012
type: story
nature: feature
title: "flai serve runs the validating lane: it pulls the next approved story into it within its limit, rebases and verifies it once, and lands it on a pass"
status: backlog
parent: E-0041
owner: alex
created: 2026-12-17T21:57:16Z
updated: 2026-12-18T00:24:14Z
transitions: []
tags: [cli]
topics: [workflow, merge-queue, acceptance, metrics]
touches: [flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/mergequeue/batch.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/land.go, flai/internal/mergequeue/log.go, flai/internal/workflow/runs.go, flai/internal/workflow/testdata, design/system/workflow.md, design/system/flai-cli.md, design/adrs, design/adrs/README.md, flai/internal/workflow/lane.go, flai/internal/workflow/lane_test.go, flai/internal/workflow/testdata/validating-board.md, flai/internal/serve/lane.go, flai/internal/serve/lane_test.go, flai/internal/serve/lane_rework_test.go, flai/internal/serve/verifyjob.go, flai/internal/mergequeue/eligible_test.go, flai/cmd/accept.go, flai/cmd/accept_lane_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md]
after: [S-1008, S-1009, S-1011]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 1007
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 68
          output: 34963
          cache_read: 3641103
          cache_write: 173778
          cost: 0.2942
        - model: claude-opus-5-5
          input: 156
          output: 53363
          cache_read: 22567038
          cache_write: 334479
          cost: 8.2571
    - kind: orchestrator
      seconds: 126
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 58
          output: 387
          cache_read: 2018447
          cache_write: 280236
          cost: 0.8421
draft: true
forecast:
  duration: 3h
  delivery: 2026-12-19T03:18:00Z
  basis: "flai forecast's 1h13m (117 s per unit over 184 done feature stories, size 37: 8 criteria, 29 touches) raised to 3h: eight tasks in five layers across workflow, serve, cmd, preview, and mergequeue; the state job gains a landing and a main-moved restart it has no part of today, flai accept a landing option beside --batch, and the close-out of a flai/ change runs integration and smoke, about 13 minutes; S-1009, of smaller scope, is forecast at 2h. Delivery is flai forecast's 01:31Z plus the 1h47m added."
  by: planner-S-1012
  at: 2026-12-18T00:21:48Z
---
# S-1012 flai serve runs the validating lane: it pulls the next approved story into it within its limit, rebases and verifies it once, and lands it on a pass

## Goal

Getting a story onto main is one step at a time, run by flai serve with no model, as S-1008's ADR decides. When the validating lane has room, flai serve takes the next approved story from review, in the order the ADR gives, and moves it into the lane. It rebases the branch onto main, runs the state's `runs` (its suites and the cluster's steps), and lands the story when they pass, as the orchestrator's or the operator's acceptance would. Nothing else lands while the lane is full, so the story it validates is never overtaken.

## Acceptance criteria

- [ ] With a workflow file whose acceptance leaves from a `validating` state with `limit: true`, flai serve moves an approved story from review into it only while the lane is under its limit, by the ADR's order, and records who approved it as who accepts it.
- [ ] Entering the lane runs its state job once (S-0810): the rebase, then the suites, then the cluster's steps. A pass lands the story through `flai accept`, as the merge queue's landing does (ADR-0176), with no further `verify_behind_main` wait, since the job verified it over the main it lands on.
- [ ] While a story validates, main moving by commits that change only `wip/`, or only `design/digest/`, `design/analysis/`, or `design/issues/` paths the branch does not change, or only paths that do not overlap the story's change set, does not restart the job, and the landing goes on over them (ADR-0282, ADR-0303). Any other move of main restarts the job at the new head, and that restart is journalled as a revalidation.
- [ ] A rebase that stops, a suite that fails, and a kluster failure send the story back to in-progress along the lane's `send-back` transition, with a reason and a thread naming the cause, the step, and the log, as today's send-backs do; the lane's room frees at once for the next story. A stop only inside the shared paths does as the ADR decides.
- [ ] Every event the lane makes (entered, job started, restarted with why, landed, sent back with cause) is journalled in a form S-1009's `rework` section reads, and a test holds the two together.
- [ ] How this relates to the merge queue is as the ADR decides: either the lane runs on the merge queue's code with a batch size equal to its limit, or the queue is held off for a project whose workflow has the lane. Never two mechanisms landing at once.
- [ ] A project with no lane in its workflow file behaves as before; the existing serve and merge-queue tests pass unchanged.
- [ ] `design/system/workflow.md` and `design/system/flai-cli.md` describe the lane's pass.

## Tasks
- T-4286 The workflow reads the validating lane by its role: the limited waiting state the acceptance leaves from, its runs, and where a story is approved
- T-4287 flai accept lands a story the lane verified, taking the state job's rebased head in place of --verified and waiting for no verify_behind_main
- T-4288 flai serve pulls the next approved story from review into the lane while it is under its limit, in the ADR's order, and records who approved it
- T-4289 The merge queue and the lane never land at once in a project, as S-1008's ADR decides
- T-4290 The lane's state job lands the story on a pass and sends it back on a stop or a failing suite, freeing the lane at once
- T-4291 A lane's state job goes on over main's moves that cannot affect the story, and restarts at main's new head on any other, journalled as a revalidation
- T-4292 A test holds the lane's journal and S-1009's rework section together: every lane event counts where the section says it does
- T-4293 workflow.md and flai-cli.md describe the validating lane's pass, and an ADR records the lane's landing where S-1008's does not

## Notes

- The merge queue already holds most of the parts: eligibility (`eligible.go`), the rebase in order (`batch.go`), landing over `wip`-only commits (`land.go`, ADR-0282), and an event log (`log.go`). The state job (`statejob.go`, S-0810) already runs a state's `runs` on entry and sends back on a failure. This story joins them under the lane's limit.
- `after`: S-1011, which makes every pass read the lane by its role, so that stories waiting in review are not rebased meanwhile.

### Planning

Written by planner-S-1012 on 2026-12-18. The plan is summarised on TH-1545, which the orchestrator approved.

What the code holds today, read on 2026-12-18:

- The state job (`flai/internal/serve/statejob.go`) starts from `verifyPass.look`'s `lookStates` every 10 seconds, once per entry into a state whose `runs` name something. A pass leaves the story where it is (`settle`, `OutcomeStayedInState`); nothing lands. A failure sends back through `Flow().SendBack` and `sendback.StateJobTitle`. It journals one method, `state.job`, at start and end. It notices a moved branch only while a cluster step waits (`movedOff`, ADR-0358 §3); it never looks at main.
- The merge queue lands through `flaiAccepter`, `flai accept --batch`, which `mergequeue.Landable` refuses without a batch in the queue's state. So the lane needs a landing option of its own in `flai accept` and `preview/accept.go`, which takes the state job's verified rebased head in place of the story head's own and skips `verify_behind_main`, as `--batch` does.
- `mergequeue.mainMovedBy` passes over `wip/` alone, by exact paths. The lane's rule is wider (criterion 3): `verify.MainPathsSince` with `storygit.FlaiFolders`, then `verify.OverlappingPaths` (ADR-0303), both exported.
- `workflow.State.Limit` and `Board.WIPLimits` exist; a waiting state's limit defaults to 3 when `wip/kanban/board.md` names none, so the tests set it. `workflow.StateRuns` gives a file with no suite keys the baseline review's runs for every state the acceptance leaves from, so the fixture names its own.
- Approval has no record outside the merge queue's `Enqueued{By}` in `.flai-cache/merge-queue/state.json`. Where the lane's approval is kept is S-1008's to decide.

Touches:

| Touch | Source | Why |
|-------|--------|-----|
| `flai/internal/serve/statejob.go`, `statejob_test.go` | declared | Land on a pass, free the lane on a send-back, and restart only over main moves that count (criteria 2 to 4). |
| `flai/internal/serve/mergequeue.go`, `mergequeue_test.go` | declared | Criterion 6: the queue held off, or run as the lane, as the ADR decides. |
| `flai/internal/mergequeue/batch.go`, `eligible.go`, `land.go`, `log.go` | declared | Kept as declared. `eligible.go` is the one a task names: `awaitsAcceptance` follows the lane once the acceptance leaves from it. The other three change only if the ADR runs the lane on the queue's code, and the task widens to them then. |
| `flai/internal/mergequeue/eligible_test.go` | layout | The queue's eligibility on the lane fixture. |
| `flai/internal/workflow/runs.go` | declared | The lane state's `runs` read for a file with suite keys. |
| `flai/internal/workflow/testdata` | declared | Kept as a folder, as declared. Its one task names `testdata/validating-board.md`, and the story's claim replaces the folder with it (ADR-0096). |
| `flai/internal/workflow/testdata/validating-board.md` | layout | S-1011 writes this fixture; this story gives `validating` its `limit: true` and its `runs`. |
| `flai/internal/workflow/lane.go`, `lane_test.go` | layout | The lane read by role: the limited waiting state the acceptance leaves from, its runs, and the state a story is approved in. Apart from `review.go`, which S-1011 changes. |
| `flai/internal/serve/lane.go`, `lane_test.go` | layout | The lane's pull within its limit, its order, and its journal (criteria 1, 5). |
| `flai/internal/serve/verifyjob.go` | layout | `look` calls the lane's pull beside `lookStates`. |
| `flai/internal/serve/lane_rework_test.go` | layout | Criterion 5's test: the lane's journal read by S-1009's rework section. |
| `flai/cmd/accept.go`, `accept_lane_test.go` | layout | The landing option criterion 2 needs. |
| `flai/internal/preview/accept.go`, `accept_test.go` | layout | The preview takes the job's verification in place of `--verified` and lists no `verify_behind_main`. |
| `docs/users/flai.md` | co-change, 45% | The `flai accept` option and what flai serve does with the lane. |
| `docs/users/flai-reference.md` | co-change, 14% | Generated from the commands' help; `TestReferenceIsCurrent` fails when it lags. |
| `docs/operators/settings.md` | co-change, 11% | Its flag index; `TestFlagIndexIsCurrent` fails on a new flag with no row. |
| `design/system/workflow.md` | declared | Criterion 8: a subsection `#### How flai serve runs the lane` under S-1008's `### The validating lane (E-0041)`, describing the pass as built and naming no story, as the orchestrator suggested on TH-1545. S-1008 writes that section and S-1011 its paragraph in § What waits on an acceptance; this story writes only its own subsection. |
| `design/system/flai-cli.md` | declared | Criterion 8: a section `### The validating lane pass` after § The merge queue pass. S-1010 writes only the **The request.** item in § The close-out job. |
| `design/adrs` | declared | Kept as a folder. The landing option refines ADR-0176's `--batch`; when S-1008's ADR does not settle what it takes in place of `--verified`, an ADR refining ADR-0176 records it, whose file `flai adr new` names. S-1008, S-1009, and S-1010 add ADRs too, so a number predicted now could be taken. |
| `design/adrs/README.md` | layout | `flai adr new` and `flai adr accept` write the index again. |

Left out of `flai touches suggest`'s list: `docs/operators/index.md` (16%), `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md` (the board and review page are S-1013's), `template/CHANGELOG.md` (the template's board is S-1013's), `design/system/strategic-agents.md` and `project-manifest.md` (no manifest key or role changes here unless the ADR adds one), and `design/system/metrics.md` (S-1009's).

`after`:

- S-1008: this story reads its ADR, which decides what approves a story into the lane and where that is kept, the lane's order, the merge queue's fate, and what a stop inside the shared paths does (criteria 1, 4, 6).
- S-1009: criterion 5's test reads its `rework` section, `flai/internal/metrics/rework.go`, over the lane's journal.
- S-1011: this story reads its fixture, `flai/internal/workflow/testdata/validating-board.md`, and the passes it makes read the acceptance's state by role, so the lane's stories, not review's, are the ones rebased.

`flai check` advises `wip.after-hub` on S-1008 and S-1009, each named by three open stories. Each `after` here reads that story's output, so it stands.

Tasks, in five layers:

1. T-4286 (the lane read by role in `workflow`) and T-4287 (the `flai accept` landing option) wait for nothing and share no path.
2. T-4288 (the lane's pull in `serve/lane.go`) and T-4289 (the merge queue held off or run as the lane) each read T-4286's `workflow.Lane`, and share no path.
3. T-4290 (land on a pass, send back by cause) runs T-4287's option and reads the approver T-4288 records.
4. T-4291 (restart only over main moves that count) changes `statejob.go` after T-4290.
5. T-4292 (the test that holds the journal and S-1009's section together) waits for T-4291, the last task that writes a lane event. T-4293 (the two documents and, if needed, an ADR) waits for T-4289 and T-4291, the last that change behaviour. The two share no path.

Topics: `metrics` was added, since T-4292 reaches S-1009's rework section.

Figures:

- Forecast: 3h, raised from `flai forecast`'s 1h13m (117 s per unit of size over 184 done feature stories, size 37: 8 criteria, 29 touches). The state job gains a landing and a main-moved restart it has no part of today, `flai accept` a landing option beside `--batch`, and five packages change. The close-out of a `flai/` change runs `integration` and `smoke`, about 13 minutes. S-1009, of smaller scope, is forecast at 2h. Delivery is `flai forecast`'s 2026-12-19T01:31Z plus the 1h47m added.
- Cost of delay: no value yet. Neither S-1012 nor E-0041 has inputs, so `flai cod` cannot work one out. TH-1540 already asks the operator for an input on E-0041 and recommends `time_lost_per_cycle: 4h`, so no second question is asked here. Once the input is set, the value is written on the next plan.
