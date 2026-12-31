---
id: S-1096
type: story
nature: improvement
title: Git state in the main checkout that stops a publish or a landing is put right only in a shell
status: done
owner: alex
created: 2026-12-30T12:33:00Z
updated: 2026-12-31T19:08:58Z
transitions:
  - to: ready
    at: 2026-12-30T13:16:13Z
    by: alex
  - to: in-progress
    at: 2026-12-31T13:35:14Z
    by: agent-S-1096
  - to: review
    at: 2026-12-31T18:02:17Z
    by: system-flow
  - to: in-progress
    at: 2026-12-31T18:20:33Z
    by: flai
  - to: review
    at: 2026-12-31T18:58:50Z
    by: agent-S-1096
  - to: validate
    at: 2026-12-31T19:02:21Z
    by: flai
  - to: done
    at: 2026-12-31T19:08:58Z
    by: orchestrator
blocked:
  - from: 2026-12-31T13:35:15Z
    until: 2026-12-31T17:59:06Z
    reason: awaiting the operator on TH-1774
  - from: 2026-12-31T17:59:06Z
    until: 2026-12-31T18:00:07Z
    reason: awaiting the operator on TH-1818
  - from: 2026-12-31T18:00:25Z
    until: 2026-12-31T18:01:19Z
    reason: awaiting the operator on TH-1818
  - from: 2026-12-31T18:58:41Z
    until: 2026-12-31T18:58:47Z
    reason: awaiting the operator on TH-1821
tags: [cli, dashboard]
topics: [dashboard, release, git]
touches: [design/adrs/README.md, flai/internal/hostapi/main_update.go, flai/internal/hostapi/main_update_test.go, flai/internal/hostapi/main_status.go, flai/internal/hostapi/main_status_test.go, flai/internal/hostapi/main_restore.go, flai/internal/hostapi/main_restore_test.go, flai/internal/hostapi/main_switch.go, flai/internal/hostapi/main_switch_test.go, flai/internal/hostapi/main_remote.go, flai/internal/hostapi/main_remote_test.go, flai/internal/hostapi/forge_branch.go, flai/internal/hostapi/forge_branch_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/guard/guard_tables.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/release/remote.go, flai/internal/release/release.go, flai/internal/release/release_test.go, flai/internal/preview/push.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/mergequeue/land.go, flai/internal/mergequeue/land_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flai/internal/serve/forgemerge.go, flai/internal/serve/forgemerge_test.go, flai/cmd/release.go, flai/cmd/release_moved_test.go, flai/cmd/release_pending_test.go, flai/cmd/release_behind_test.go, flai/cmd/push.go, flai/cmd/push_test.go, flai/cmd/accept_remote.go, flai/cmd/accept_remote_test.go, flai/cmd/forge.go, flai/cmd/forge_test.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, flaiover/src/lib/publish.ts, flaiover/src/lib/components/MainCheckout.svelte, flaiover/src/lib/components/MainCheckout.svelte.test.ts, flaiover/src/lib/components/MainCheckoutNotice.svelte, flaiover/src/lib/components/MainCheckoutNotice.svelte.test.ts, flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts, flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, flaiover/src/routes/ops/checkout/+page.svelte, flaiover/src/routes/api/checkout/+server.ts, flaiover/src/routes/api/checkout/checkout.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, design/components/flaiover/src/lib/components/MainCheckout.examples.json, design/components/flaiover/src/lib/components/MainCheckoutNotice.examples.json, design/components/flaiover/src/lib/components/PublishBanner.examples.json, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md, docs/users/flaiover.md, docs/users/flai-reference.md, design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md, design/issues/summary.md, design/adrs/0429-the-dashboard-puts-git-right-in-the-main-checkout-through-host-api-methods-that.md, design/issues/I-0621-git-clean-up-after-a-step-flai-could-not-finish-and-a-push-of-main-outside-a.md, design/issues/I-0622-set-the-changes-aside-fails-on-a-file-whose-deletion-is-staged-though-git-made.md, flai/cmd/hostapi_reads_test.go, flai/internal/hostapi/additions_test.go, flaiover/src/lib/checkout.ts, flaiover/src/routes/ops/checkout/checkout.svelte.test.ts, design/system/workflow.md, docs/operators/runbooks/migrate.md, flai/cmd/release_remote_test.go, flai/internal/hostapi/writes_test.go]
after: [S-1095]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 11470
  priced_by: harness
  turns:
    - day: 2026-12-31
      ceremony: 1
      test_runs: 17
      work: 140
  subagents:
    - type: verifier
      runs: 6
      calls: 49
      cost: 3.2542
      last: 2026-12-31T18:27:57Z
  models:
    - model: claude-opus-5-6
      input: 33380
      output: 315056
      cache_read: 34584865
      cache_write: 1772900
      cost: 27.5348
    - model: claude-sonnet-5-6
      input: 112
      output: 86418
      cache_read: 4742788
      cache_write: 766189
      cost: 3.2542
  strategic:
    - kind: planner
      seconds: 559
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 62
          output: 52464
          cache_read: 10221939
          cache_write: 426860
          cost: 6.5088
    - kind: orchestrator
      seconds: 660
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 133
          output: 926
          cache_read: 4920031
          cache_write: 1130785
          cost: 7.7161
        - model: claude-sonnet-5-6
          input: 44
          output: 247
          cache_read: 1498522
          cache_write: 249751
          cost: 0.9139
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: flai
    at: 2026-12-30T12:33:00Z
  value: 75
  by: planner-S-1096
  at: 2026-12-30T13:05:55Z
forecast:
  duration: 5h
  delivery: 2026-12-31T23:15:00Z
  basis: "Its own forecast of 5h; 1st in the pull order with an in-progress limit of 1, behind S-1102."
  by: flai
  at: 2026-12-31T13:20:53Z
finalized:
  by: alex
  at: 2026-12-30T13:16:04Z
waivers:
  - criterion: The cause I-0490 describes no longer occurs, with a test that reproduces it where one fits
    reason: out of scope
    by: alex
    at: 2026-12-31T18:00:59Z
evidence:
  - criterion: "I-0490 is closed with `flai issue close I-0490 --reason` saying what fixed it"
    commit: 74cf889dda0cb4307ca648cac07873a1bc445f48
    files: [design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md, design/issues/summary.md]
    test: "I-0490 reads closed with its reason; the close-out's flai check passed at 60ec4b9e2"
    by: agent-S-1096
    at: 2026-12-31T18:58:43Z
---
# S-1096 Git state in the main checkout that stops a publish or a landing is put right only in a shell

## Goal

This story remediates [I-0490](../../../design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md), "Git state in the main checkout that stops a publish or a landing is put right only in a shell". The issue recommends this solution:

S-1046 puts right the uncommitted changes that hold a landing, an acceptance, or the preflight. The host API's write `main.stash` sets aside only the files a hold names, in a stash named for the hold, `flai: <hold> hold for <story> at <time>`, and never drops one. The action **Set the changes aside** carries it on the merge queue panel's held-back row, on an acceptance refused as `dirty_main`, on a hand `flai accept --batch` of a story the landing held back, and on the preflight hold's thread for the files a tier's lint fails on.

What stays open here:

- A remote that has moved. A merge over the remote can conflict, and only the merger settles a conflict, so the fetch, the rebase, and the publish again stay a shell step.
- Adding the remote, with `git remote add origin`.
- Deleting a story's branch from the remote, with `git push origin --delete`, when flai could not.
- Restoring a stash **Set the changes aside** made: found by its name with `git stash list`, restored with `git stash apply <stash>`.
- A main checkout left on another branch, as in the instance of 2026-12-20.
- The other rows of the inventory in `design/system/flaiover-dashboard.md` that name this issue as their gap, such as A24, B6, B7, B14, B92, B117, and C43 for a moved remote.

## Acceptance criteria
- [ ] The cause I-0490 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0490 is closed with `flai issue close I-0490 --reason` saying what fixed it

## Tasks
- T-4723 An ADR says how the dashboard puts git right in the main checkout: each change is tried first, a conflict changes nothing, and no commit, branch, or stash is lost
- T-4724 main.update merges a moved remote's commits into main once a trial merge is clean, and the publish preview carries it as an action
- T-4725 main.status reads the main checkout's branch, its remote, the stashes flai made, and the story branches left on origin
- T-4726 The refusals of a publish and a push over a moved remote carry Take the remote's commits
- T-4727 main.restore brings back the changes of a stash flai made, and main.switch puts a main checkout left on another branch back on main
- T-4728 main.remote adds the project's origin, and forge.branch_delete deletes a story's branch from origin at the commit shown
- T-4729 The forge's refusals and the set-aside words name the buttons that add the remote, delete a story's branch on origin, and restore a stash
- T-4730 Ops › Main checkout shows the main checkout's branch, remote, stashes, and leftover branches on origin, each with its button
- T-4731 The board says when the main checkout is off main, and the publish banner and the merge queue panel draw their git step as a button
- T-4732 The guides and the design say how the dashboard puts git right in the main checkout, and the steps still left to a shell have an issue of their own
- T-4733 I-0490 is closed with what fixed it

## Notes

Cost of delay inputs set by flai from I-0490. time_lost_per_cycle 30m: 30m per occurrence × 2 occurrences ÷ 2 cycles of 168h (first reported 2026-12-16T16:26:27Z, 13.8 days before this story).

### Planning

Planned by planner-S-1096 on 2026-12-30. The plan is summarised on TH-1774, which asks the operator to confirm three choices.

The proposed solution. Each of the five steps the goal names becomes a host API method with a button. One new page, Ops › Main checkout, holds them all, and the messages that name a step today carry its button.

The choices TH-1774 asks about, and what the tasks assume until it is answered:

1. A merge of the remote's commits that conflicts, pushing main outside a publish, and the inventory's rows B7, B119, B144, B145, B150, B157, B158, and B166 go to a new issue. This narrows the goal's last item, which names B7.
2. A main checkout off main is warned about and holds nothing.
3. The story stays one. T-4728 is the task that would leave it.

The orchestrator recommends all three and asks for two additions, which the tasks hold already, since they stand under any answer: `main.switch` never takes a story branch's commits to main (T-4723, T-4727, T-4730), and the new issue names `git push origin main` before a change to pull-request acceptance (T-4732).

`after`:

- S-1095: this story reads the rule for the project's main branch, and the check that the main checkout is on it, which S-1095's T-4719 writes in `flai/internal/storygit/projectmain.go`. T-4724, T-4725, and T-4727 call it.

Not in `after`: S-1092 changes how host methods are registered, in files this story changes too. This story reads none of its output, so a trial merge judges the two.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `flai/internal/hostapi/main_*.go`, `forge_branch.go`, and their tests | Layout: new files, one per method, beside `maincheckout.go`, which holds `main.stash`. |
| `action_spec.go`, `writes_actions.go`, `reads.go`, `contract_test.go`, `guardreads_test.go`, `writes_test.go`, `reads_test.go`, `guard_tables.go`, `flaiover/src/lib/server/agent.ts` | Layout and D-0612: the lists every new host method joins. |
| `flai/internal/actions/action.go` and its test | Layout and D-0800: a constructor lands with its method. |
| `flai/internal/release/remote.go`, `release.go`, `flai/internal/preview/push.go`, `flai/cmd/release.go`, `push.go`, and their tests | Goal: rows B14, B92, B117, and C43. |
| `flai/internal/serve/forge.go`, `forgemerge.go`, `flai/cmd/accept_remote.go`, `forge.go`, and their tests | Goal and design: rows A24, A25, B6, B87, and B160. |
| `flai/internal/mergequeue/land.go`, `flai/internal/serve/mergequeue.go`, `flai/internal/preview/accept.go`, and their tests | Design: rows A18, B89, and B94, whose words say no button restores a stash. |
| `MainCheckout.svelte`, `MainCheckoutNotice.svelte`, the page and route under `ops/checkout` and `api/checkout`, `sitemenu.ts`, and their tests | Layout: the page and the notice. |
| `PublishBanner.svelte`, `MergeQueue.svelte`, `publish.ts`, `board/+page.svelte`, and their tests | Goal: rows C36 and C43. Co-change: 9% to 12%. |
| `design/components/**/*.examples.json`, three files | Layout: a component's examples stay in step with its props. |
| `design/system/flaiover-dashboard.md`, `flai-cli.md`, `docs/operators/index.md`, `docs/users/flai.md`, `flaiover.md`, `flai-reference.md` | Design and co-change, 9% to 19%: each describes these steps today. |
| `design/adrs/README.md` | Layout: the index. The ADR's own file has no number yet. |
| I-0490's file and `design/issues/summary.md` | Criterion 2. The new issue's file has no number yet. |

Left out, with why:

- `docs/operators/settings.md`, co-change 7% to 13%: it changes when a flag or a setting does, and none does here.
- `SiteMenu.svelte`, co-change 9%: the file is gone, and `sitemenu.ts` holds the rail's pages.
- `flai/internal/sendback`, `issues`, `check`, and `upgrade`: they hold the rows left to the new issue.

Forecast 5h, raised from flai's 2h48m. The eight finished stories S-1039 to S-1046 each added one or two host methods with their button and took 1h01m to 4h03m of agent time, median 2h17m. This one adds five writes, a read, and a page. Delivery is flai's, moved by the 2h12m added.

Cost of delay 75 USD a week, flai's figure unchanged: 30m a cycle at 150 USD an hour. The issue's first instance measured no cost, so the 30m rests on the second.
- 2026-12-31T18:20:33Z: moved to in-progress: the operator alex replied on TH-1821: "fix it"
- 2026-12-31T19:02:21Z: moved to validate: approved by orchestrator at 2026-12-31T19:01:24Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 60ec4b9e27e12bad29aa4080d785e63beb306e0d
- Lane: S-1096-20261231T190222Z
- Enqueued verified: 60ec4b9e27e12bad29aa4080d785e63beb306e0d
- At: 2026-12-31T19:08:58Z

Verdict: criterion 2 is met and the finding of TH-1821 is settled at 60ec4b9e2; criterion 1 is waived by the operator.

- 2: design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md, design/issues/summary.md
