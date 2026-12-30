---
id: D-0833
title: "Plan for S-1095: four tasks in three layers, forecast 1h19m, 82 USD a week, and one solution to confirm: Recommended: confirm the solution: `flai upgrade start` and `finish` refuse a main checkout…"
kind: answer
sources: [TH-1773, S-1095, I-0510]
topics: [template, git, flai, cli, go, code, all]
paths: [flai/internal/storygit/projectmain.go, flai/internal/storygit/projectmain_test.go, flai/internal/upgrade/session.go, flai/internal/upgrade/session_test.go, flai/internal/upgrade/finish.go, flai/internal/upgrade/finish_test.go, flai/cmd/upgrade_session.go, flai/cmd/upgrade_session_test.go, docs/users/flai-reference.md, design/system/template.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/runbooks/migrate.md, design/issues/I-0510-a-template-upgrade-session-cuts-its-branch-from-the-main-checkout-s-head-not.md, design/issues/summary.md]
date: 2026-12-30
status: absorbed
absorbed_by: "design/system/template.md#the-upgrade-session"
asked_again: []
cited: []
---

# D-0833 Plan for S-1095: four tasks in three layers, forecast 1h19m, 82 USD a week, and one solution to confirm: Recommended: confirm the solution: `flai upgrade start` and `finish` refuse a main checkout…

The operator, alex, answered TH-1773 at 2026-12-30T13:15:48Z.

What was asked:

```text
S-1095 is planned as four tasks in three layers. I-0510 recommends no solution, so the plan proposes one.
```

The answer:

```text
**Recommended:** confirm the solution: `flai upgrade start` and `finish` refuse a main checkout that is off main, and `start` names a branch in the way. Keep the four tasks as planned, and add a short ADR for the rule that says which branch is main.

**Why refuse:**

- **It does what ADR-0398 §1 already says.** The upgrade's branch is cut from main's head commit. `Start` in `flai/internal/upgrade/session.go` reads `git rev-parse HEAD` instead, whatever branch is checked out.
- **The fault at `finish` is real.** `finishMainBranch` in `finish.go` answers the branch checked out, so the upgrade would land there.
- **Cutting from main's head alone is weaker.** The lock and the manifest would still come from the other branch, and `finish` would still merge into it.
- **A setting in `system-flow.yaml` is exact**, but every project would have to keep it right for a rare case.

**What to add:** the planner says no ADR is needed. ADR-0398 says "main" but not how flai tells which branch that is. The order (origin's default, a local `main`, a local `master`, the branch checked out) is a new rule that a tool enforces, and `design/conventions/decisions.md` asks for an ADR for one. S-1096 may use the same check. So the planner should add to T-4719 an ADR that refines ADR-0398, with its cost for a project on `develop`, and `design/adrs/README.md` to the touches.

**The plan fits the story:**

- Four tasks in three layers, 15 file touches, and no folder.
- T-4720's first test reproduces the case on authstar, which is the test criterion 1 asks for.
- The forecast is 1h19m, flai's own figure.
- The value is 82 USD a week, where flai gave 122.50. The planner left out the occurrence that was the analyzer confirming the fault. The input is unchanged.

**Why this needs you:** the rule for main is a decision not yet recorded, and the story's goal asks for a proposal before anything is built.

**What happens next:** S-1095 stays a draft until this is answered. Once you confirm, the planner adds the ADR to T-4719, and I finalize the story.

Source: design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md § 1. The branch and the worktree
```

S-1095 built it so, and closed I-0510 with it. ADR-0418 holds the rule that says which branch is main. Two things were left to I-0490, which S-1096 remediates: the dashboard cannot put a main checkout back on main, and an acceptance or a sync still takes the branch checked out as main.

Sources: TH-1773; S-1095; I-0510.
