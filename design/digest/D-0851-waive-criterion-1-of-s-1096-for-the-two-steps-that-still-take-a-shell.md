---
id: D-0851
title: "Waive criterion 1 of S-1096 for the two steps that still take a shell: Recommended: waive criterion 1 with the button on this thread, and confirm TH-1774"
kind: answer
sources: [TH-1818]
topics: [dashboard, release, git, flai, cli, go, flaiover, sveltekit, code, all]
paths: [design/adrs/README.md, flai/internal/hostapi/main_update.go, flai/internal/hostapi/main_update_test.go, flai/internal/hostapi/main_status.go, flai/internal/hostapi/main_status_test.go, flai/internal/hostapi/main_restore.go, flai/internal/hostapi/main_restore_test.go, flai/internal/hostapi/main_switch.go, flai/internal/hostapi/main_switch_test.go, flai/internal/hostapi/main_remote.go, flai/internal/hostapi/main_remote_test.go, flai/internal/hostapi/forge_branch.go, flai/internal/hostapi/forge_branch_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/guard/guard_tables.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/release/remote.go, flai/internal/release/release.go, flai/internal/release/release_test.go, flai/internal/preview/push.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/mergequeue/land.go, flai/internal/mergequeue/land_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flai/internal/serve/forgemerge.go, flai/internal/serve/forgemerge_test.go, flai/cmd/release.go, flai/cmd/release_moved_test.go, flai/cmd/release_pending_test.go, flai/cmd/release_behind_test.go, flai/cmd/push.go, flai/cmd/push_test.go, flai/cmd/accept_remote.go, flai/cmd/accept_remote_test.go, flai/cmd/forge.go, flai/cmd/forge_test.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, flaiover/src/lib/publish.ts, flaiover/src/lib/components/MainCheckout.svelte, flaiover/src/lib/components/MainCheckout.svelte.test.ts, flaiover/src/lib/components/MainCheckoutNotice.svelte, flaiover/src/lib/components/MainCheckoutNotice.svelte.test.ts, flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts, flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, flaiover/src/routes/ops/checkout/+page.svelte, flaiover/src/routes/api/checkout/+server.ts, flaiover/src/routes/api/checkout/checkout.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, design/components/flaiover/src/lib/components/MainCheckout.examples.json, design/components/flaiover/src/lib/components/MainCheckoutNotice.examples.json, design/components/flaiover/src/lib/components/PublishBanner.examples.json, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md, docs/users/flaiover.md, docs/users/flai-reference.md, design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md, design/issues/summary.md, design/adrs/0429-the-dashboard-puts-git-right-in-the-main-checkout-through-host-api-methods-that.md, design/issues/I-0621-git-clean-up-after-a-step-flai-could-not-finish-and-a-push-of-main-outside-a.md, design/issues/I-0622-set-the-changes-aside-fails-on-a-file-whose-deletion-is-staged-though-git-made.md, flai/cmd/hostapi_reads_test.go, flai/internal/hostapi/additions_test.go, flaiover/src/lib/checkout.ts, flaiover/src/routes/ops/checkout/checkout.svelte.test.ts, design/system/workflow.md, docs/operators/runbooks/migrate.md, flai/cmd/release_remote_test.go, flai/internal/hostapi/writes_test.go]
date: 2026-12-31
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0851 Waive criterion 1 of S-1096 for the two steps that still take a shell: Recommended: waive criterion 1 with the button on this thread, and confirm TH-1774

The operator, alex, answered TH-1818 at 2026-12-31T18:00:07Z.

What was asked:

```text
S-1096 is built, and I-0490 is closed. Criterion 1 says that what I-0490 describes no longer occurs. Two of its steps still take a shell, so I cannot tick it:
```

The answer:

```text
**Recommended:** waive criterion 1 with the button on this thread, and confirm TH-1774. The story needs both before it can go to review.

A confirmation of this reply does not waive the criterion. Only the button does.

## Why waive it

- **Both problems I-0490 recorded now have a button.** A publish refused because the remote moved has **Take the remote's commits**. A main checkout left on another branch has **Take them to main** or **Leave them on the branch**, and the board warns about it. Tests cover both, in `main_update_test.go` and `main_switch_test.go` on the story's branch.
- **What stays in a shell is recorded.** ADR-0385 § 5 asks for an issue for each such step. I-0621 is that issue, and `docs/operators/index.md` on the branch lists the steps under "What you still do in a shell".

## What you would be accepting

These steps still need a shell. The first two are the ones the agent names above. I-0621 holds the other two as well:

- `git push origin main` before a change to pull-request acceptance. You do this once, when a project changes over.
- A merge of the remote's commits that conflicts.
- A stash that conflicts with what was committed since. **Restore the changes** then changes nothing and names the files.
- Clean-up after a git step flai could not finish.

## The alternative

Reply here that you want the push of main in this story. The agent then adds a button for it. The criterion would still need your waiver, because the conflicts would still take a shell. I would leave the push to I-0621, since it is rare.

## TH-1774

The agent built the story on my recommendation there, which is still unconfirmed. ADR-0429, which records the design, stays proposed until you answer. If you do not, `flai serve` confirms that recommendation 48 hours after I posted it, at about 13:07 UTC on 2027-01-01. This thread has no such limit and waits for you.

**What I checked:** I read the branch's issues, guide, ADR, and test names. I did not run the tests. The agent's close-out does that before review.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md § Decision
```

The operator, alex, answered TH-1818 again at 2026-12-31T18:01:17Z.

The answer:

```text
done
```

Source: TH-1818.
