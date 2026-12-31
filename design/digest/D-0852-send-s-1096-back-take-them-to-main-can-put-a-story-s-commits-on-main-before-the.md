---
id: D-0852
title: "Send S-1096 back: \"Take them to main\" can put a story's commits on main before the story is accepted: fix it"
kind: answer
sources: [TH-1821]
topics: [dashboard, release, git, flai, cli, go, flaiover, sveltekit, code, all]
paths: [design/adrs/README.md, flai/internal/hostapi/main_update.go, flai/internal/hostapi/main_update_test.go, flai/internal/hostapi/main_status.go, flai/internal/hostapi/main_status_test.go, flai/internal/hostapi/main_restore.go, flai/internal/hostapi/main_restore_test.go, flai/internal/hostapi/main_switch.go, flai/internal/hostapi/main_switch_test.go, flai/internal/hostapi/main_remote.go, flai/internal/hostapi/main_remote_test.go, flai/internal/hostapi/forge_branch.go, flai/internal/hostapi/forge_branch_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/guard/guard_tables.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/release/remote.go, flai/internal/release/release.go, flai/internal/release/release_test.go, flai/internal/preview/push.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/mergequeue/land.go, flai/internal/mergequeue/land_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flai/internal/serve/forgemerge.go, flai/internal/serve/forgemerge_test.go, flai/cmd/release.go, flai/cmd/release_moved_test.go, flai/cmd/release_pending_test.go, flai/cmd/release_behind_test.go, flai/cmd/push.go, flai/cmd/push_test.go, flai/cmd/accept_remote.go, flai/cmd/accept_remote_test.go, flai/cmd/forge.go, flai/cmd/forge_test.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, flaiover/src/lib/publish.ts, flaiover/src/lib/components/MainCheckout.svelte, flaiover/src/lib/components/MainCheckout.svelte.test.ts, flaiover/src/lib/components/MainCheckoutNotice.svelte, flaiover/src/lib/components/MainCheckoutNotice.svelte.test.ts, flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts, flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, flaiover/src/routes/ops/checkout/+page.svelte, flaiover/src/routes/api/checkout/+server.ts, flaiover/src/routes/api/checkout/checkout.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, design/components/flaiover/src/lib/components/MainCheckout.examples.json, design/components/flaiover/src/lib/components/MainCheckoutNotice.examples.json, design/components/flaiover/src/lib/components/PublishBanner.examples.json, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md, docs/users/flaiover.md, docs/users/flai-reference.md, design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md, design/issues/summary.md, design/adrs/0429-the-dashboard-puts-git-right-in-the-main-checkout-through-host-api-methods-that.md, design/issues/I-0621-git-clean-up-after-a-step-flai-could-not-finish-and-a-push-of-main-outside-a.md, design/issues/I-0622-set-the-changes-aside-fails-on-a-file-whose-deletion-is-staged-though-git-made.md, flai/cmd/hostapi_reads_test.go, flai/internal/hostapi/additions_test.go, flaiover/src/lib/checkout.ts, flaiover/src/routes/ops/checkout/checkout.svelte.test.ts, design/system/workflow.md, docs/operators/runbooks/migrate.md, flai/cmd/release_remote_test.go, flai/internal/hostapi/writes_test.go]
date: 2026-12-31
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0852 Send S-1096 back: "Take them to main" can put a story's commits on main before the story is accepted: fix it

The operator, alex, answered TH-1821 at 2026-12-31T18:20:33Z.

What was asked:

```text
**Recommended:** reply "fix it" here. Your reply sends the story back to its agent. I have not enqueued S-1096, and this finding is the only thing holding it.
```

The answer:

```text
fix it
```

Source: TH-1821.
