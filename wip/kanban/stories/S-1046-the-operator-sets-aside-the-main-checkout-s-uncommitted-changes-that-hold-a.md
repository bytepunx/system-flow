---
id: S-1046
type: story
nature: improvement
title: The operator sets aside the main checkout's uncommitted changes that hold a landing or a publish, from the hold's thread and the merge queue, through a host API method
status: backlog
parent: E-0043
owner: alex
created: 2026-12-23T04:02:12Z
updated: 2026-12-23T04:25:42Z
transitions: []
tags: [cli, dashboard]
topics: [dashboard, merge-queue, release]
touches: [flai/internal/hostapi/maincheckout.go, flai/internal/hostapi/maincheckout_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/contract_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/mergequeue/land.go, flai/internal/mergequeue/land_test.go, flai/internal/serve/lane.go, flai/internal/serve/lane_test.go, flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai-reference.md, design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md, design/issues/summary.md]
after: [S-1031, S-1032]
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
    - kind: orchestrator
      seconds: 5
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 24
          cache_read: 107006
          cache_write: 14805
          cost: 0.0456
forecast:
  duration: 1h30m
  delivery: 2026-12-25T22:06:00Z
  basis: "Raised from flai forecast's 44m: a git write on the operator's main checkout with real-git tests of each refusal, a hold carried through three places, a queue button, and docs."
  by: system-flow
  at: 2026-12-23T04:12:37Z
finalized:
  by: alex
  at: 2026-12-23T04:25:42Z
---
# S-1046 The operator sets aside the main checkout's uncommitted changes that hold a landing or a publish, from the hold's thread and the merge queue, through a host API method

## Goal

When uncommitted changes in the main checkout stop the merge queue's landing or a publish, flai's hold says to commit the files or run `git stash push -- <paths>` in a shell ([I-0490](../../../design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md)). A host API method sets those paths aside in a named stash, which can be restored. The hold's thread and the merge queue draw **Set the changes aside**, and the landing goes on once it has run. A remote that has moved is settled as S-1030 decides: by the publish's own retry, or a row in the operators guide.

## Acceptance criteria

- [ ] A host API write method, such as `main.stash`, stashes only the paths the hold names, under a name that says which hold and when, and returns the stash's name. It refuses when a path it was given is not among the main checkout's uncommitted changes, or when the main checkout is mid-rebase or mid-merge. It is registered with the host action S-1030 decides.
- [ ] The dirty-main hold (`preview.DirtyMainMessage` in `flai/internal/preview/accept.go`, and the text in `flai/internal/mergequeue/land.go`) carries **Set the changes aside** with its paths, on the lane's hold thread (`flai/internal/serve/lane.go`) and in the merge queue's reasons. The operator's words name no command, and say how to get the changes back.
- [ ] The merge queue (`MergeQueue.svelte`) draws the action where it shows the hold, and the queue goes on once the run passes.
- [ ] What S-1030 settles for a remote that has moved is done, or recorded in the operators guide with its reason.
- [ ] Tests cover the method, refused and run; the hold's action; and the queue's button.
- [ ] The operators guide's I-0490 row is dropped or narrowed to what stays. `docs/users/flai-reference.md` lists the method. I-0490 is closed, or records what is left.

## Tasks
- T-4449 A host API method stashes only the main checkout paths a hold names, under a name that says which hold
- T-4450 The dirty-main hold carries Set the changes aside with its paths, on the lane's thread and in the queue's reasons
- T-4451 The merge queue draws Set the changes aside where it shows the dirty-main hold
- T-4452 The operators guide's I-0490 row is dropped or narrowed, the flai reference lists the method, and I-0490 is closed or updated

## Notes

One of the epic's proposed story 5. Stashing changes the operator's own work in the main checkout. That is why the method takes only the paths the hold names, keeps them in a named stash, and never drops one.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/hostapi/maincheckout.go`, `maincheckout_test.go` (new), `writes_methods.go`, `contract_test.go` | Criterion 1. Layout: `writeMethods` merges the spec lists. D-0612 for `contract_test.go`. |
| `flai/internal/preview/accept.go`, `flai/internal/mergequeue/land.go`, `flai/internal/serve/lane.go`, and their tests | Criteria 2 and 4. Layout: `DirtyMainMessage`, the stash text in `land.go`, and the lane's hold thread. S-1034 changes `lane.go` too; a trial merge judges it. |
| `flaiover/src/lib/components/MergeQueue.svelte` and its test | Criterion 3. S-1037 changes it too. |
| `docs/operators/index.md`, `docs/users/flai-reference.md`, the I-0490 file, `design/issues/summary.md` | Criterion 6. |
| `design/system/flai-cli.md` | Co-change, 16%, and design: the merge queue's holds are described there. |

Not taken: `docs/users/flai.md` (17%). No folder touch.

`after`:

- S-1031: this story reads its action type, for the hold's action.
- S-1032: this story reads its `Actions.svelte`, for the merge queue's button.

Figures:

- Forecast 1h30m, raised from `flai forecast`'s 44m. A git write on the operator's main checkout needs real-git tests of each refusal. The hold's action is carried through three places before the queue's button.
- Cost of delay: waiting for the epic's input on TH-1580.
