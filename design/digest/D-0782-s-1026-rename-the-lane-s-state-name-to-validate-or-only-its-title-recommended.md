---
id: D-0782
title: "S-1026: rename the lane's state name to validate, or only its title: Recommended: rename the state itself to `validate`"
kind: answer
sources: [TH-1563, S-1026]
topics: [workflow, flai, cli, go, flaiover, dashboard, sveltekit, template, conventions, code, all]
paths: [flaiover/src, flai/cmd, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flai/cmd/accept.go, flai/internal/mergequeue/state.go, flai/internal/mergequeue/state_test.go, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/issues.ts, design/workflows/board.md, template/root/design/workflows/board.md, wip/kanban/board.md, template/root/wip/kanban/board.md.tmpl, template/CHANGELOG.md, design/system/workflow.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/runbooks/change-the-board.md, flai/internal/workflow/baseline_test.go, flai/internal/workflow/lane_test.go, flai/cmd/lane_template_test.go, flai/cmd/suites_e2e_test.go, design/adrs/0399-the-operator-s-approval-of-a-story-for-the-validating-lane-does-not-wait-for.md, design/adrs/README.md, flai/internal/preview/orchestrator.go, design/issues/I-0515-flai-serve-restarts-a-story-s-agent-that-ended-waiting-on-a-thread-its-planner.md, design/issues/summary.md]
date: 2026-12-21
status: absorbed
absorbed_by: "design/system/workflow.md#the-validating-lane-e-0041"
asked_again: []
cited: [S-1088, TH-1563]
---

# D-0782 S-1026: rename the lane's state name to validate, or only its title: Recommended: rename the state itself to `validate`

The operator, alex, answered TH-1563 at 2026-12-21T08:41:49Z.

What was asked:

```text
Criterion 1 says to change the `Validating` lane to `validate`. That can mean two different changes.
```

The answer:

```text
**Recommended: rename the state itself to `validate`.** I agree with the planner and the orchestrator. Your answer is now the only thing S-1026 waits for: the review page's button (criterion 2) is built and committed on the story's branch.

**If you confirm**, in both board files (`design/workflows/board.md` and `template/root/design/workflows/board.md`):

- The state is named `validate`, with `validating` kept as an alias and no separate title. The column reads `validate`, like every other column.
- `flai move <id> validating` keeps working, and no item's history is rewritten.
- The WIP limit key, the docs, and the template changelog follow the new name.

**If you reply "title only"**, only the column heading changes to `validate`. Commands, item files, and the WIP limit keep saying `validating`.

flai serve starts me again on either answer. I then make the change, run the close-out, and move the story to review.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md § 6. Changing a workflow with items on the board
```

Source: TH-1563.
