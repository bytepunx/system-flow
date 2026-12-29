---
id: S-1046
type: story
nature: improvement
title: The operator sets aside the main checkout's uncommitted changes that hold a landing or a publish, from the hold's thread and the merge queue, through a host API method
status: done
parent: E-0043
owner: alex
created: 2026-12-23T04:02:12Z
updated: 2026-12-28T23:53:29Z
transitions:
  - to: ready
    at: 2026-12-24T22:33:57Z
    by: alex
  - to: in-progress
    at: 2026-12-25T01:15:42Z
    by: agent-S-1046
  - to: review
    at: 2026-12-25T03:49:22Z
    by: agent-S-1046
  - to: validate
    at: 2026-12-25T22:43:04Z
    by: flai
  - to: in-progress
    at: 2026-12-25T22:43:06Z
    by: flai
  - to: review
    at: 2026-12-25T23:26:18Z
    by: agent-S-1046
  - to: validate
    at: 2026-12-28T18:55:50Z
    by: flai
  - to: in-progress
    at: 2026-12-28T18:55:52Z
    by: flai
  - to: review
    at: 2026-12-28T19:41:47Z
    by: agent-S-1046
  - to: validate
    at: 2026-12-28T23:26:26Z
    by: flai
  - to: done
    at: 2026-12-28T23:53:29Z
    by: alex
tags: [cli, dashboard]
topics: [dashboard, merge-queue, release]
touches: [flai/internal/hostapi/maincheckout.go, flai/internal/hostapi/maincheckout_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/contract_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/mergequeue/land.go, flai/internal/mergequeue/land_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, design/components/flaiover/src/lib/components/MergeQueue.examples.json, flaiover/src/lib/server/agent.ts, flai/cmd/accept.go, flai/cmd/queue.go, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/workflow.md, docs/operators/index.md, docs/users/flai-reference.md, docs/users/flai.md, docs/users/flaiover.md, design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md, design/issues/summary.md, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/writes_spec.go, design/issues/I-0539-flaiover-s-write-tests-tear-the-main-checkout-s-flai-cache-serve-requests-json.md, design/issues/I-0551-every-host-api-story-appends-to-the-same-last-lines-of-writetables-required.md]
after: [S-1030, S-1031, S-1032]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 14600
  priced_by: harness
  turns:
    - day: 2026-12-25
      ceremony: 13
      work: 172
    - day: 2026-12-28
      ceremony: 2
      work: 48
  subagents:
    - type: general-purpose
      runs: 4
      calls: 246
      cost: 12.6981
      last: 2026-12-25T03:14:47Z
  models:
    - model: claude-opus-5-5
      input: 2745
      output: 239735
      cache_read: 80946221
      cache_write: 2372897
      cost: 36.0282
  strategic:
    - kind: planner
      seconds: 511
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 108
          output: 38456
          cache_read: 4445462
          cache_write: 196215
          cost: 3.2284
    - kind: orchestrator
      seconds: 294
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 66
          output: 473
          cache_read: 2183495
          cache_write: 255146
          cost: 0.919
        - model: claude-opus-5-6
          input: 12
          output: 78
          cache_read: 458471
          cache_write: 92652
          cost: 0.6235
forecast:
  duration: 1h45m
  delivery: 2026-12-25T03:12:00Z
  basis: "Its own forecast of 1h45m; 3rd in the pull order with an in-progress limit of 4, behind S-1014, S-1041, S-1042, S-1043, S-1044, S-0241 and S-1045."
  by: flai
  at: 2026-12-24T23:54:37Z
finalized:
  by: alex
  at: 2026-12-23T04:25:42Z
---
# S-1046 The operator sets aside the main checkout's uncommitted changes that hold a landing or a publish, from the hold's thread and the merge queue, through a host API method

## Goal

When uncommitted changes in the main checkout stop the merge queue's landing or a publish, flai's hold says to commit the files or run `git stash push -- <paths>` in a shell ([I-0490](../../../design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md)). A host API method sets those paths aside in a named stash, which can be restored. The hold's thread and the merge queue draw **Set the changes aside**, and the landing goes on once it has run. A remote that has moved is settled as S-1030 decides: by the publish's own retry, or a row in the operators guide.

## Acceptance criteria

- [x] A host API write method, such as `main.stash`, stashes only the paths the hold names, under a name that says which hold and when, and returns the stash's name. It refuses when a path it was given is not among the main checkout's uncommitted changes, or when the main checkout is mid-rebase or mid-merge. It is registered with the host action S-1030 decides.
- [x] The dirty-main hold (`preview.DirtyMainMessage` in `flai/internal/preview/accept.go`, and the text in `flai/internal/mergequeue/land.go`) carries **Set the changes aside** with its paths, on the lane's hold thread (`flai/internal/serve/lane.go`) and in the merge queue's reasons. The operator's words name no command, and say how to get the changes back.
- [x] The merge queue (`MergeQueue.svelte`) draws the action where it shows the hold, and the queue goes on once the run passes.
- [x] What S-1030 settles for a remote that has moved is done, or recorded in the operators guide with its reason.
- [x] Tests cover the method, refused and run; the hold's action; and the queue's button.
- [x] The operators guide's I-0490 row is dropped or narrowed to what stays. `docs/users/flai-reference.md` lists the method. I-0490 is closed, or records what is left.

## Tasks
- T-4449 A host API method stashes only the main checkout paths a hold names, under a name that says which hold
- T-4450 The dirty-main hold carries Set the changes aside with its paths, on the lane's thread and in the queue's reasons
- T-4451 The merge queue draws Set the changes aside where it shows the dirty-main hold
- T-4452 The operators guide's I-0490 row is dropped or narrowed, the flai reference lists the method, and I-0490 is closed or updated

## Notes

One of the epic's proposed story 5. Stashing changes the operator's own work in the main checkout. That is why the method takes only the paths the hold names, keeps them in a named stash, and never drops one.

### Planning

Revisited by planner-S-1046 on 2026-12-23, against what S-1030 (in review) writes on its branch: [ADR-0402](../../../design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md) and the inventory in `design/system/flaiover-dashboard.md`. Before that, planner-E-0043 revisited it for TH-1582.

What S-1030 settles for this story:

- Rows A18 (`holdWords.text`, `flai/internal/serve/mergequeue.go`, the merge queue's and the validating lane's hold thread), B89 (`DirtyMainMessage`), B94 (`HeldBackText` in `land.go`, `holds` in `eligible.go`), and C36 (the held-back row in `MergeQueue.svelte`) land here, as a new method.
- A remote that has moved (A24, B6, B7, B14, B92, C43) stays a gap under I-0490: a merge over the remote can conflict, and only the merger settles it. S-1030 writes that in the operators guide's row, so criterion 4 is met by narrowing that row, not by code.
- Its section D says `lane.go`'s `laneNotPulled` and `lane_land.go`'s `landWaits` write log lines, not threads. The lane's operator thread on a main checkout that is not clean is A18, in `mergequeue.go`. `lane_land.go` still calls `DirtyMainMessage`, so its log text changes with it.
- ADR-0402 names no host action for a new method. Assumed: `main.stash` takes none, as `accept.run` takes none, because a hand acceptance meets the same hold while the merge queue is off. Its follow is `run` (`run.status`, ADR-0402 § follow kinds), and it carries a `confirm`, since it changes the operator's own work.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/hostapi/maincheckout.go`, `maincheckout_test.go` (new), `writes_methods.go`, `contract_test.go` | Declared. Criterion 1. Layout: `writeMethods` merges the spec lists. D-0612 for `contract_test.go`. |
| `flai/internal/hostapi/writes_test.go` | Layout: its tables cover every write method. |
| `flai/internal/actions/action.go`, `action_test.go` | Added. Layout: S-1031 writes the package, and S-1033 and S-1034 add their constructors there; the hold's **Set the changes aside** is one more. |
| `flai/internal/preview/accept.go`, `flai/internal/mergequeue/land.go`, `flai/internal/serve/lane.go`, and their tests | Declared. Criteria 2 and 4. `lane.go` is kept since the story declares it, though S-1030's section D finds no thread there. S-1035 changes `preview/accept.go` and `land.go` too; a trial merge judges them. |
| `flai/internal/mergequeue/eligible.go`, `eligible_test.go` | Layout: the merge queue's `dirty_main` reason is built there (`holds`, row B94). |
| `flai/internal/serve/lane_land.go`, `lane_land_test.go` | Layout: the lane's dirty-main landing wait calls `preview.DirtyMainMessage` there. |
| `flai/internal/serve/mergequeue.go`, `mergequeue_test.go` | Design: row A18. S-1034 changes this file first; a trial merge judges it. |
| `flaiover/src/lib/components/MergeQueue.svelte` and its test | Declared. Criterion 3, row C36. S-1037 changes it too. |
| `design/components/flaiover/src/lib/components/MergeQueue.examples.json` | Layout: its examples carry the `dirty_main` reason's `command`. |
| `flaiover/src/lib/server/agent.ts` | Layout: `REQUIRED_METHODS`, which `contract_test.go` reads, lists the methods the dashboard calls. |
| `flai/cmd/accept.go`, `flai/cmd/queue.go` | Layout: `docs/users/flai-reference.md` is generated from their help (`scripts/flai-reference.sh`), which names the stash command today. |
| `docs/operators/index.md`, `docs/users/flai-reference.md`, the I-0490 file, `design/issues/summary.md` | Declared. Criterion 6. |
| `design/system/flai-cli.md` | Declared. Co-change, 16%, and design: the merge queue's holds and the host methods are described there. |
| `design/system/workflow.md`, `design/system/flaiover-dashboard.md`, `docs/users/flai.md`, `docs/users/flaiover.md` | Design and co-change: each names `git stash push -- <files>` for `dirty_main`, or the merge queue panel's copy button; the dashboard design's inventory rows A18, B89, B94, and C36 move to done. |

Not taken: `flai/cmd/board.go`, which prints the reason's `Command` for a reader in a shell; it stays unchanged while `Command` stays on the reason. `flai/internal/hostapi/writes_actions.go`, since the method adds no host action. Co-change's next files (`docs/operators/settings.md` 9%, `design/adrs/README.md` 5%) bear on no criterion. No folder touch.

`after`:

- S-1030: this story reads its ADR-0402 and the settled inventory, for the action's shape and follow and what is done for a remote that has moved (criteria 1 and 4).
- S-1031: this story reads its `flai/internal/actions` package and the `flai-actions` block on thread entries, for the hold's action.
- S-1032: this story reads its `Actions.svelte`, for the merge queue's button.

Figures:

- Forecast 1h45m, kept above `flai forecast`'s 1h15m over 32 touches (size 38). A git write on the operator's main checkout needs real-git tests of each refusal. The hold's action is carried through five producers (the acceptance blocker, the queue's reason, the queue's landing, the lane's landing, the hold thread) before the queue's button. The two `actions` touches added are one constructor, within the figure. Delivery is flai's 2026-12-25T06:17Z moved by the 30 minutes added.
- Cost of delay: no value. `flai cod` refuses, since neither S-1046 nor E-0043 has inputs. TH-1580 asks the operator for `time_lost_per_cycle` on E-0043 (3h recommended); the value is written once it is set.
- 2026-12-25T22:43:04Z: moved to validate: approved by alex at 2026-12-25T22:42:18Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-25T22:43:06Z: moved to in-progress: state job S-1046-20261225T224305Z on entering validate: the rebase stopped on conflicts in flai/internal/actions/action_test.go: the rebase of story/S-1046 onto main stopped on conflicts in flai/internal/actions/action_test.go, which flai aborted, so the branch is as it was; its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1046.state.log
- 2026-12-28T18:55:50Z: moved to validate: approved by alex at 2026-12-28T18:53:50Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-28T18:55:52Z: moved to in-progress: state job S-1046-20261228T185551Z on entering validate: the rebase stopped on conflicts in docs/operators/index.md, flaiover/src/lib/server/agent.ts: the rebase of story/S-1046 onto main stopped on conflicts in docs/operators/index.md, flaiover/src/lib/server/agent.ts, which flai aborted, so the branch is as it was; its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1046.state.log
- 2026-12-28T23:26:26Z: moved to validate: approved by alex at 2026-12-28T23:25:47Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
