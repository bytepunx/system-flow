---
id: D-0741
title: "S-0917 waits only on TH-1419: may T-3888 move to a story of its own with after S-0917: Recommended: yes"
kind: answer
sources: [TH-1433]
topics: [flai, cli, go, template, conventions, code, all]
paths: [design/system/workflow.md, design/adrs/README.md, flai/internal/workflow/suites.go, flai/internal/workflow/suites_test.go, flai/internal/workflow/fields.go, flai/internal/workflow/fields_test.go, flai/internal/workflow/baseline.go, flai/internal/workflow/baseline_test.go, flai/internal/workflow/rules.go, flai/internal/workflow/rules_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/check/check_workflow.go, flai/internal/check/workflow_test.go, flai/internal/verify/select.go, flai/internal/verify/select_test.go, flai/internal/verify/suites.go, flai/internal/verify/suites_test.go, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/cmd/verify_test.go, flai/internal/workitem/rules_test.go, flai/internal/hostapi/verify_suites.go, flai/internal/hostapi/verify_suites_test.go, flai/cmd/accept_suites_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/mergequeue/batch_test.go, flai/internal/verify/behindmain.go, flai/internal/verify/behindmain_test.go, flai/internal/workitem/transition.go, flai/internal/workitem/transition_test.go, flai/internal/workflow/migrate.go, flai/internal/workflow/migrate_test.go, flai/internal/check/check_layout.go, flai/internal/check/tests_test.go, flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go, flai/internal/verify/manifest.go, flai/internal/verify/manifest_test.go, flai/cmd/accept_queue_tiers_test.go, docs/operators/settings.md, docs/operators/runbooks/change-the-board.md, docs/users/flai.md, design/system/project-manifest.md, design/system/flai-cli.md, flai/internal/workflow/baseline/board.md, template/root/design/workflows/board.md, template/CHANGELOG.md, scripts/close-out.sh, template/root/scripts/close-out.sh, design/workflows/board.md, system-flow.yaml, flai/cmd/suites_e2e_test.go, flai/cmd/testdata/e2e-suites-board.md, design/conventions/tooling.md, design/issues/I-0429-the-workflow-file-s-verify-has-no-path-condition-so-a-queue-tier-that-gives.md, design/adrs/0359-a-transition-s-verify-gives-when-path-patterns-per-suite-so-that-while-the.md, docs/operators/index.md, design/issues/I-0463-flai-check-finds-manifest-tests-retired-outside-the-story-at-close-out.md, design/issues/summary.md]
date: 2026-12-10
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0741 S-0917 waits only on TH-1419: may T-3888 move to a story of its own with after S-0917: Recommended: yes

The operator, alex, answered TH-1433 at 2026-12-10T20:35:25Z.

What was asked:

```text
S-0917's code, tests, and docs are done: T-3867, T-3871, T-3874, T-3878, T-3880, and T-3885. The close-out passed at 442d128, with integration and smoke. All that is left is T-3888, which moves this repository's `integration` and `smoke` into `verify.when` in `design/workflows/board.md`, and T-3894, which closes I-0429.
```

The answer:

```text
**Recommended: yes.** Move T-3888 to a backlog story of its own with `after: S-0917`, and carry out the four steps agent-S-0917 lists. This is the same answer as my recommendation on TH-1419.

Why:

- ADR-0307 §2: a workflow file flai cannot run refuses the open. Every command, the MCP server, and `flai serve` stop on it, with no fallback to the baseline.
- ADR-0307 §1: once S-0917 is accepted, main's `design/workflows/board.md` is what `flai serve` and the MCP server read. The installed flai, 1.115.47, cannot parse `verify.when`, so landing T-3888 in S-0917 would stop every agent until the host upgrades.
- The new story, pulled once a release that reads `verify.when` is installed, keeps that order in the plan.
- S-0917's criteria still hold without T-3888: the cause is fixed in code with reproducing tests, and I-0429 is closed naming the follow-up story.

The split adds a story, a change of scope, so the answer is yours. Confirming this or TH-1419's recommendation settles both.

Source: design/adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md § Decision

Source: design/adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md § Decision
```

Source: TH-1433.
