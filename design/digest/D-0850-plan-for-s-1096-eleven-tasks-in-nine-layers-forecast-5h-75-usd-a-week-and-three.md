---
id: D-0850
title: "Plan for S-1096: eleven tasks in nine layers, forecast 5h, 75 USD a week, and three choices to confirm: Recommended: confirm all three choices as the planner recommends, with the eleven tasks as…"
kind: answer
sources: [TH-1774]
topics: [dashboard, release, git, flai, cli, go, flaiover, sveltekit, code, all]
paths: [design/adrs/README.md, flai/internal/hostapi/main_update.go, flai/internal/hostapi/main_update_test.go, flai/internal/hostapi/main_status.go, flai/internal/hostapi/main_status_test.go, flai/internal/hostapi/main_restore.go, flai/internal/hostapi/main_restore_test.go, flai/internal/hostapi/main_switch.go, flai/internal/hostapi/main_switch_test.go, flai/internal/hostapi/main_remote.go, flai/internal/hostapi/main_remote_test.go, flai/internal/hostapi/forge_branch.go, flai/internal/hostapi/forge_branch_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/guard/guard_tables.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/release/remote.go, flai/internal/release/release.go, flai/internal/release/release_test.go, flai/internal/preview/push.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/mergequeue/land.go, flai/internal/mergequeue/land_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flai/internal/serve/forgemerge.go, flai/internal/serve/forgemerge_test.go, flai/cmd/release.go, flai/cmd/release_moved_test.go, flai/cmd/release_pending_test.go, flai/cmd/release_behind_test.go, flai/cmd/push.go, flai/cmd/push_test.go, flai/cmd/accept_remote.go, flai/cmd/accept_remote_test.go, flai/cmd/forge.go, flai/cmd/forge_test.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, flaiover/src/lib/publish.ts, flaiover/src/lib/components/MainCheckout.svelte, flaiover/src/lib/components/MainCheckout.svelte.test.ts, flaiover/src/lib/components/MainCheckoutNotice.svelte, flaiover/src/lib/components/MainCheckoutNotice.svelte.test.ts, flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts, flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, flaiover/src/routes/ops/checkout/+page.svelte, flaiover/src/routes/api/checkout/+server.ts, flaiover/src/routes/api/checkout/checkout.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, design/components/flaiover/src/lib/components/MainCheckout.examples.json, design/components/flaiover/src/lib/components/MainCheckoutNotice.examples.json, design/components/flaiover/src/lib/components/PublishBanner.examples.json, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md, docs/users/flaiover.md, docs/users/flai-reference.md, design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md, design/issues/summary.md, design/adrs/0429-the-dashboard-puts-git-right-in-the-main-checkout-through-host-api-methods-that.md, design/issues/I-0621-git-clean-up-after-a-step-flai-could-not-finish-and-a-push-of-main-outside-a.md, design/issues/I-0622-set-the-changes-aside-fails-on-a-file-whose-deletion-is-staged-though-git-made.md, flai/cmd/hostapi_reads_test.go, flai/internal/hostapi/additions_test.go, flaiover/src/lib/checkout.ts, flaiover/src/routes/ops/checkout/checkout.svelte.test.ts, design/system/workflow.md, docs/operators/runbooks/migrate.md, flai/cmd/release_remote_test.go]
date: 2026-12-31
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0850 Plan for S-1096: eleven tasks in nine layers, forecast 5h, 75 USD a week, and three choices to confirm: Recommended: confirm all three choices as the planner recommends, with the eleven tasks as…

The operator, alex, answered TH-1774 at 2026-12-31T17:59:05Z.

What was asked:

```text
S-1096 is planned as eleven tasks in nine layers. It gives each of the five steps the goal names a button on the dashboard. Three choices are yours.
```

The answer:

```text
**Recommended:** confirm all three choices as the planner recommends, with the eleven tasks as planned. Make two additions, given below: one to the new issue, and one refusal in T-4727.

## The three choices

1. **Leave the listed steps to a new issue: yes.** ADR-0385 § 5 allows this: a step with no reason to stay in a shell is a gap, and has an issue. The rows left out are clean-up after flai's own step failed. For example, in B7 flai already rebases main itself, and stops only on a conflict, an uncommitted edit in the way, or a failed clean-up.
2. **Warn when the checkout is off main, and hold nothing: yes.** On authstar the state went unseen, and the board's notice answers that. The cost is that accepted work still lands on the wrong branch until someone acts on the notice. The alternative, refusing, stops the whole board if flai guesses main wrongly.
3. **Keep one story: yes.** T-4728 shares its files and its page with the other tasks, so a split saves about an hour here and adds a second close-out.

## Two additions

- **The new issue (T-4732) also names `git push origin main` before a change to pull-request acceptance.** I-0490's first instance names that step, and `docs/operators/index.md` still asks for it. The plan leaves out only the first push to an empty remote. Without this, I-0490 closes with one of its own steps recorded nowhere.
- **`main.switch` with `take` refuses a `story/S-nnnn` branch (T-4727, and T-4723's ADR).** `take` fast-forwards main to the branch's commits. On a story's branch that would put the story on main with no acceptance. `leave` still works there, and the commits stay on the branch.

## The plan fits the story

- Eleven tasks in nine layers, each touch a file and no folder.
- T-4724 and T-4727 reproduce the issue's two instances with real git, which is the test criterion 1 asks for.
- The forecast is 5h, where `flai forecast` gives 2h48m. The planner raised it because this story adds five writes, a read, and a page, where the eight it compares with added one or two methods each.
- The value is 75 USD a week, the same as `flai cod` gives.
- `after: [S-1095]` is right: three tasks call the check that S-1095 writes. S-1095 waits on TH-1773.

**Why this needs you:** choice 1 narrows the story's goal, and the rest are design decisions not yet recorded.

**What happens next:** S-1096 stays a draft until this is answered. Once you confirm, the planner writes the two additions into T-4723, T-4727, and T-4732, and I finalize the story.

Source: design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md § Decision
```

Source: TH-1774.
