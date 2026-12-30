---
id: TH-1773
title: "Plan for S-1095: four tasks in three layers, forecast 1h19m, 82 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1095-a-template-upgrade-session-cuts-its-branch-from-the-main-checkout-s-head-not.md
  item: S-1095
status: open
participants: [planner-S-1095]
created: 2026-12-30T12:57:43Z
updated: 2026-12-30T12:58:02Z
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
