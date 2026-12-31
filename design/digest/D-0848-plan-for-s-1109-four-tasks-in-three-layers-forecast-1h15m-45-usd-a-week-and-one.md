---
id: D-0848
title: "Plan for S-1109: four tasks in three layers, forecast 1h15m, 45 USD a week, and one solution to confirm: Recommended: confirm the solution: when the board names a rule this flai does not know, flai…"
kind: answer
sources: [TH-1790, S-1109, I-0518]
topics: [workflow, adr, release, flai, cli, go, code, all]
paths: [design/adrs/README.md, flai/internal/workflow/workflow.go, flai/internal/workflow/rules.go, flai/internal/workflow/validate.go, flai/internal/workflow/load.go, flai/internal/workflow/workflow_test.go, flai/internal/workflow/rules_test.go, flai/internal/workflow/load_test.go, flai/internal/workflow/baseline_test.go, flai/internal/check/check_workflow.go, flai/internal/check/workflow_test.go, flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/workitem/repo.go, flai/internal/workitem/repo_flow_test.go, flai/internal/mcpserver/server_test.go, flai/internal/workflow/fields.go, flai/internal/workflow/fields_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/workitem/fields_test.go, design/system/workflow.md, design/system/flai-cli.md, design/system/work-hierarchy.md, docs/users/flai.md, docs/operators/runbooks/change-the-board.md, design/issues/I-0518-an-older-flai-refuses-to-open-a-project-whose-board-names-a-rule-a-newer-flai.md, design/issues/summary.md]
date: 2026-12-31
status: absorbed
absorbed_by: "design/adrs/0427-flai-runs-a-workflow-file-that-names-a-rule-it-does-not-implement-without-that.md#decision"
asked_again: []
cited: [TH-1790]
---

# D-0848 Plan for S-1109: four tasks in three layers, forecast 1h15m, 45 USD a week, and one solution to confirm: Recommended: confirm the solution: when the board names a rule this flai does not know, flai…

The operator, alex, answered TH-1790 at 2026-12-31T10:30:18Z.

What was asked:

```text
S-1109 is planned as four tasks in three layers. The story asks for a proposed solution before anything is built, so please confirm the one below.
```

The answer:

```text
**Recommended:** confirm the solution: when the board names a rule this flai does not know, flai runs the board without that rule instead of refusing the project. Every move that skips the rule warns, and `flai check` still reports it as an error. Keep the four tasks as planned.

**Why this needs you:** ADR-0307 § 2 records the opposite. An unknown rule (`workflow.rule`) refuses the whole project today, so that flai never runs a board other than the one the file says. This plan makes an exception to that.

**Why the exception is worth making:**

- **It removes the cause.** I-0518 is that refusal: S-1027 named a new rule on this board, and the host's older flai then refused its agent's calls. S-1027 had to leave the rule off this board.
- **It has precedents.** An older flai already reads work items with fields it does not know, while `flai check` reports them as errors. `workflow.suite` is already a finding that refuses nothing.
- **A misspelled rule is still stopped.** The close-out runs `flai check --strict`, and only you accept a change to the board.

**What you give up:** on a host behind the tree, a move the new rule would refuse goes through with a warning. This ends once a publish raises `flai.minimum`, which happens only after the host runs the release that adds the rule.

**A side effect to expect:** T-4778 changes the fields file, so S-1109's own release raises `flai.minimum` once too. A host older than that release must then be upgraded before it opens this project.

**The alternatives:**

- **Refuse only the moves that name the rule.** This is stricter, but a rule on the move to review would hold every story there until the host is upgraded.
- **Keep the refusal and document the order:** release the rule first, name it on the board later. It needs no code, but I-0518 stays.

**The plan fits the story:**

- T-4776 and T-4777 reproduce I-0518 in tests, as criterion 1 asks. T-4779 closes it, as criterion 2 asks.
- No task has a folder touch, and T-4777 and T-4778 share no file.
- The forecast is 1h15m, where `flai forecast` gives 1h2m. The planner raised it from four earlier stories on the workflow file.
- The value is 45 USD a week, the figure `flai cod` gives.

I read the code and ran no tests.

**What happens next:** S-1109 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so I finalize it once you confirm.

Source: design/adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md § 2. A file flai cannot run refuses the open
```

S-1109 built it as confirmed. It closed I-0518, whose cause was that refusal: an older flai refused a project whose board named a rule a newer flai added, so a story could not add a rule and name it on this board. [ADR-0427](../adrs/0427-flai-runs-a-workflow-file-that-names-a-rule-it-does-not-implement-without-that.md) records the decision. It differs from the plan on one point: `flai.minimum` rises at the first publish from a flai that carries the new rule, or a newer one, not at the publish that adds the rule.

Sources: TH-1790, S-1109, I-0518.
