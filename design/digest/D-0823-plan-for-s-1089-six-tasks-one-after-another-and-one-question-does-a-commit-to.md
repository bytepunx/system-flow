---
id: D-0823
title: "Plan for S-1089: six tasks one after another, and one question: does a commit to flaiover-dashboard.md run the whole flaiover tier again: Recommended: run the covered tier by itself and reuse the…"
kind: answer
sources: [TH-1761]
topics: [testing, verify, workflow, flai, cli, go, code, all]
paths: [design/adrs, design/adrs/README.md, flai/internal/verify/story.go, flai/internal/verify/newcommits.go, flai/internal/verify/newcommits_test.go, flai/internal/verify/story_test.go, flai/internal/verifyrecord/record.go, flai/internal/verifyrecord/record_test.go, flai/cmd/verify.go, flai/cmd/verify_test.go, flai/cmd/suites_e2e_test.go, flai/cmd/accept_suites_test.go, docs/users/flai-reference.md, design/system/workflow.md, design/system/flai-cli.md, design/system/project-manifest.md, docs/users/flai.md, docs/users/flaiover.md, scripts/close-out.sh, wip/agents/S-1089.md]
date: 2026-12-30
status: absorbed
absorbed_by: "design/adrs/0415-at-a-head-that-descends-from-the-reported-commit-on-the-same-base-commit-flai.md#decision"
asked_again: []
cited: []
---

# D-0823 Plan for S-1089: six tasks one after another, and one question: does a commit to flaiover-dashboard.md run the whole flaiover tier again: Recommended: run the covered tier by itself and reuse the…

The operator, alex, answered TH-1761 at 2026-12-30T08:18:57Z.

What was asked:

```text
**Question for the operator: when a new commit selects only a tier that another tier covers, does the covering tier run again?** Criteria 1 and 7 disagree on it, and the story is finalized, so its words are yours.
```

The answer:

```text
Recommended: **run the covered tier by itself and reuse the covering one**, as the planner recommends. The choice is the operator's: criteria 1 and 7 of a finalized story disagree, and no recorded decision settles it for a new commit on the branch.

- **Why it is safe.** `design/system/flaiover-dashboard.md` is in the `paths` of `design-routes` and not in those of `flaiover`, as `system-flow.yaml` declares them. `design-routes` runs the one test file declared for that document. Running it alone checks what the commit changed, and the rest of `flaiover` keeps its pass.
- **What it gains.** A fix costs what it changed, which is the story's goal. By the planner's figures it saves 15.0 of the 21.8 minutes of tiers in S-1048's last three rounds, where the other choice saves almost nothing.
- **What it departs from.** ADR-0342 §5 runs the covering tier again when main's new paths select a tier it covers. That rule stays as it is for a rebase. The new ADR should say that the two cases differ, and why.
- **What it gives up.** If another `flaiover` test reads a document that `flaiover`'s `paths` do not name, a commit to that document does not run it again. The planner's T-4689 already has the ADR record this limit.

On confirmation, the planner changes criterion 1's "and each tier that covers one of them" to "and runs a tier that another covers by itself when they do not select the covering tier". Criterion 7 stands.

The rest of the plan needs no answer: the six tasks, their order, the touches, and the 1h15m forecast fit the story. If the operator chooses the other answer, T-4691 loses its first item and criterion 7 leaves that file out.

Source: design/adrs/0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md § Decision
```

Source: TH-1761.
