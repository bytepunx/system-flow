---
id: S-1150
type: story
nature: remediation
title: flai takes the branch checked out in the main checkout as the main branch, so sync, the review lane, resolve, send-back, accept, and the merge queue rebase stories onto any branch left there
status: ready
owner: alex
created: 2027-01-02T08:59:08Z
updated: 2027-01-02T12:40:46Z
transitions:
  - to: ready
    at: 2027-01-02T10:56:50Z
    by: orchestrator
tags: [cli]
topics: [git, acceptance, merge-queue, workflow]
touches: [design/adrs/README.md, design/system/flai-cli.md, design/system/workflow.md, flai/internal/storygit/storygit.go, flai/internal/storygit/projectmain.go, flai/internal/storygit/trial.go, flai/internal/storygit/storygit_test.go, flai/internal/storygit/projectmain_test.go, flai/internal/storygit/refs_test.go, flai/internal/storygit/trial_test.go, flai/internal/storygit/sync_test.go, flai/internal/storygit/open_test.go, flai/internal/storygit/folder_test.go, flai/internal/storygit/committed_test.go, flai/internal/storygit/delegate_settings_test.go, flai/internal/designsystem/proposals_test.go, flai/internal/mergequeue/eligible_test.go, flai/internal/mergequeue/batch_test.go, flai/internal/mergequeue/land_test.go, flai/internal/mergequeue/state_test.go, flai/internal/mergequeue/preflight_test.go, flai/internal/preview/accept_test.go, flai/internal/verify/story_test.go, flai/internal/serve/forge_test.go, flai/internal/serve/kluster_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/verifyjob_test.go, flai/cmd/check_test.go, flai/cmd/verify_test.go, flai/cmd/kluster_test.go, flai/cmd/accept_test.go, flai/cmd/stream.go, docs/users/flai-reference.md, flai/internal/preview/accept.go, flai/internal/preview/accept_off_main_test.go, flai/cmd/accept.go, flai/cmd/branch.go, flai/cmd/accept_off_main_test.go, flai/internal/mergequeue/preflight.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/lane.go, flai/internal/serve/lane_test.go, flai/internal/serve/lane_land_test.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/issues/stories.go, flai/internal/issues/stories_test.go, flaiover/src/lib/components/MainCheckoutNotice.svelte, flaiover/src/lib/components/MainCheckoutNotice.svelte.test.ts, flaiover/src/lib/components/MainCheckout.svelte, flaiover/src/lib/components/MainCheckout.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, docs/users/flai.md, docs/operators/index.md, docs/operators/runbooks/migrate.md, design/issues/I-0606-flai-takes-the-branch-checked-out-in-the-main-checkout-as-the-main-branch-so.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 38
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 21
          output: 8444
          cache_read: 2205707
          cache_write: 233328
          cost: 1.3411
    - kind: orchestrator
      seconds: 271
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 22
          output: 158
          cache_read: 1357806
          cache_write: 192264
          cost: 1.9672
        - model: claude-sonnet-5-6
          input: 12
          output: 71
          cache_read: 253812
          cache_write: 110699
          cost: 0.1771
    - kind: delegate
      seconds: 60
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 12
          output: 125
          cache_read: 499839
          cache_write: 177893
          cost: 0.8468
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: flai
    at: 2027-01-02T08:59:08Z
  value: 37.5
  by: planner-S-1150
  at: 2027-01-02T10:49:01Z
forecast:
  duration: 2h33m
  delivery: 2027-01-02T20:25:00Z
  basis: "Its own forecast of 2h33m; 8th in the pull order with an in-progress limit of 2, behind S-1159, S-1167, S-0998, S-1166, S-1156, S-1118, S-1153, S-1149 and S-1147."
  by: flai
  at: 2027-01-02T12:40:46Z
finalized:
  by: orchestrator
  at: 2027-01-02T10:55:09Z
---
# S-1150 flai takes the branch checked out in the main checkout as the main branch, so sync, the review lane, resolve, send-back, accept, and the merge queue rebase stories onto any branch left there

## Goal

This story remediates [I-0606](../../../design/issues/I-0606-flai-takes-the-branch-checked-out-in-the-main-checkout-as-the-main-branch-so.md), "flai takes the branch checked out in the main checkout as the main branch, so sync, the review lane, resolve, send-back, accept, and the merge queue rebase stories onto any branch left there". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0606 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0606 is closed with `flai issue close I-0606 --reason` saying what fixed it

## Tasks
- T-4982 An ADR says flai's git steps take the project's main branch, and that nothing lands while the main checkout is off it
- T-4983 storygit answers the project's main branch whatever the main checkout has checked out, so a sync and a new story branch never take another
- T-4984 The board and the Main checkout page say that nothing lands until the main checkout is back on main
- T-4985 flai accept refuses while the main checkout is off main, and its preview names the branch and the way back
- T-4986 The validating lane and the merge queue hold while the main checkout is off main, and send no story back for it
- T-4987 A send-back and a story's start commit nothing on another branch left in the main checkout, and record main's own head
- T-4988 The guides say what waits and what goes on while the main checkout is off main, and I-0606 is closed

## Notes

Cost of delay inputs set by flai from I-0606. time_lost_per_cycle 15m: 15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T14:08:38Z, 2.8 days before this story; under one cycle counts as one).

### Planning

The plan is on TH-1878: flai works from the project's main branch whatever is checked out, and nothing lands while the main checkout is off main. The delegate confirmed it at 2027-01-02T10:52:34Z, with the orchestrator's addition: each refusal and hold names the way out of a wrong guess at main, with a remote and with none. The plan reverses ADR-0429 §7 for landings. T-4982, T-4983, T-4985, T-4986, and T-4988 carry the addition.

The story declared no touches. Every one is predicted:

- **References.** `flai touches suggest --refs MainBranch` lists 35 files. Nine of them change: `flai-cli.md`, `storygit.go`, `projectmain.go`, `trial.go`, `preview/accept.go`, `cmd/accept.go`, `cmd/branch.go`, `mergequeue/preflight.go`, and `sendback.go`. ADR-0418 is accepted, so it stays as it is. The other callers get the right branch from `MainBranch` itself, so they are left out.
- **Layout.** The test files that script git's answer to `rev-parse --abbrev-ref HEAD`, found by searching for it, and the tests beside each changed file. `accept_off_main_test.go` is new, in `flai/internal/preview` and `flai/cmd`. `serve/mergequeue.go` and `serve/lane.go` hold the words of the preflight's thread, and `issues/stories.go` the commit before a story's branch is cut. The two `MainCheckout` components say that work lands on the other branch. `cmd/stream.go` and `flai-reference.md` say that a sync goes onto the branch checked out.
- **Design.** `workflow.md` and `flaiover-dashboard.md` describe the lane, the queue, and the board's notice that the story changes. So do `flaiover.md`, `flai.md`, the operators guide, and the migration runbook.
- **Co-change.** With the files of `storygit` and the preview, `flai touches suggest` adds `cmd/accept.go`, `cmd/branch.go`, and the merge queue's tests, already named. `orchestrator.go`, `eligible.go`, `land.go`, `state.go`, and `reads.go` are left out, since no task changes them.
- **The issue.** I-0606 and `summary.md`, for the close.

No touch is a folder. The ADR's own file has no name yet.

The figures:

- **Forecast, 2h33m.** flai's own, kept. S-1096, on the same part of flai, took 3h11m for 84 touches, and S-1095 took 51m for 15. About 20 of this story's 59 touches are one scripted answer in a test, which balances the real-git tests the other tasks need. flai keeps the delivery current as the pull order changes.
- **Cost of delay, 37.50 USD a week.** flai's own, kept: 15m lost in a cycle of a week at 150 USD an hour. The one occurrence sent one story back. S-1095 and S-1096 have since removed what left the branch there and added a button to go back, so nothing speaks for more.

It has no `after`: S-1095 and S-1096, whose rule and page it uses, are done.
