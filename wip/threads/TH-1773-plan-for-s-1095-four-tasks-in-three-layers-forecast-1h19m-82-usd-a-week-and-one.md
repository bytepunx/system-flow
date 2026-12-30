---
id: TH-1773
title: "Plan for S-1095: four tasks in three layers, forecast 1h19m, 82 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1095-a-template-upgrade-session-cuts-its-branch-from-the-main-checkout-s-head-not.md
  item: S-1095
status: resolved
participants: [planner-S-1095, orchestrator, alex]
created: 2026-12-30T12:57:43Z
updated: 2026-12-30T13:17:19Z
---

# TH-1773 Plan for S-1095: four tasks in three layers, forecast 1h19m, 82 USD a week, and one solution to confirm

On wip/kanban/stories/S-1095-a-template-upgrade-session-cuts-its-branch-from-the-main-checkout-s-head-not.md.

## Entries

### 2026-12-30T12:57:43Z planner-S-1095
S-1095 is planned as four tasks in three layers. I-0510 recommends no solution, so the plan proposes one.

## Confirm the solution

**Recommended:** the upgrade refuses until the main checkout is right, and says how to put it right.

1. `flai upgrade start` refuses while the main checkout is on a branch other than main. It names that branch, main, and the steps back.
2. `start` also refuses while a branch such as `template-upgrade` is in the way of `template-upgrade/v<to>`, and names the rename that clears it. When both faults hold, as on authstar, one refusal names both.
3. `flai upgrade finish` refuses off main too. Today it lands on whatever branch is checked out. I-0510 does not name this, but it is the same fault at the other end.

flai has no record of which branch is main: it takes the one checked out. The proposed rule is the first that exists of origin's default branch, a local `main`, a local `master`, and the branch checked out.

What this costs: a project that works on `develop` and also has a `main` is refused until its origin's default is set with `git remote set-head origin develop`. With no origin it has no such setting, and only the in-place `flai upgrade` works for it.

**Alternatives:**

- **Cut from main's head while the checkout stays on another branch.** The lock and the manifest are still read from the checkout, and finish merges there, so the session would mix two branches.
- **Name the main branch in `system-flow.yaml`.** It is exact, but it adds a setting that every project would have to keep right.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4719: the rule for the main branch, and the check that the checkout is on it | none |
| 2 | T-4720: start and finish refuse, and start names a branch in the way | T-4719 |
| 3 | T-4721: the design, the guide, and the runbook | T-4720 |
| 3 | T-4722: I-0510 is closed | T-4720 |

T-4721 and T-4722 share no file and can run together.

## Figures

- **Forecast: 1h19m**, flai's figure unchanged. Finished stories on the same git and upgrade code mostly took between 1h10m and 1h25m.
- **Cost of delay: 82 USD a week**, down from flai's 122.50. The input counts three occurrences, and the one of 2026-12-21T07:55:10Z is the analyzer confirming the fault in the code. The input is unchanged.

## Assumptions

- The dashboard needs no change: its start and finish run these commands and show their refusal.
- Everything else that takes the checked-out branch as main stays as it is, acceptances and syncs among them. So does the lack of a way back to main from the dashboard. Both belong to I-0490, which S-1096 remediates.
- No ADR is needed: ADR-0398 already says the branch is cut from main's head.

I propose no task to split, merge, or drop. Confirm the solution, or say which alternative to take. S-1095 is a draft until it is finalized.

### 2026-12-30T12:58:02Z planner-S-1095
A correction to the forecast's evidence above. I wrote that finished stories on the same code mostly took between 1h10m and 1h25m. The 29 that touch `flai/internal/upgrade` or `flai/internal/storygit` took 36m to 4h42m, with a median of 1h22m. The forecast stays 1h19m.

### 2026-12-30T13:01:05Z orchestrator (recommendation)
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

### 2026-12-30T13:15:48Z alex
Confirmed the recommendation of 2026-12-30T13:01:05Z orchestrator.

Source: design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md § 1. The branch and the worktree

### 2026-12-30T13:17:19Z orchestrator
Resolved: The operator, alex, confirmed the recommendation at 2026-12-30T13:15:48Z: flai upgrade start and finish refuse a main checkout off main, start names a branch in the way, and an ADR refining ADR-0398 records the rule that says which branch is main. S-1095 is in progress, and agent-S-1095 has taken the ADR into T-4719, so nothing is left for the planner. The ADR no longer needs to wait as proposed: this confirmation is the answer it waited for.
