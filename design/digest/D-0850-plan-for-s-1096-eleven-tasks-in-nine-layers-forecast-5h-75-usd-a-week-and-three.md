---
id: D-0850
title: "Plan for S-1096: eleven tasks in nine layers, forecast 5h, 75 USD a week, and three choices to confirm: Recommended: confirm all three choices as the planner recommends, with the eleven tasks as…"
kind: answer
sources: [TH-1774, S-1096, I-0490, I-0621]
topics: [dashboard, release, git, cli]
paths: [flai/internal/hostapi/main_update.go, flai/internal/hostapi/main_status.go, flai/internal/hostapi/main_restore.go, flai/internal/hostapi/main_switch.go, flai/internal/hostapi/main_remote.go, flai/internal/hostapi/forge_branch.go]
date: 2026-12-31
status: absorbed
absorbed_by: "design/adrs/0429-the-dashboard-puts-git-right-in-the-main-checkout-through-host-api-methods-that.md#decision"
asked_again: []
cited: [T-4982, TH-1878]
---

# D-0850 Plan for S-1096: eleven tasks in nine layers, forecast 5h, 75 USD a week, and three choices to confirm: Recommended: confirm all three choices as the planner recommends, with the eleven tasks as…

The dashboard's buttons that put git right in the main checkout leave some steps in a shell, and a main checkout off main holds nothing. The operator, alex, settled both by confirming the orchestrator's recommendation on TH-1774 at 2026-12-31T17:59:05Z:

- **What stays in a shell went to a new issue, [I-0621](../issues/I-0621-git-clean-up-after-a-step-flai-could-not-finish-and-a-push-of-main-outside-a.md)**, and I-0490 closed on the rest. ADR-0385 § 5 allows it: a step with no reason to stay in a shell is a gap, and has an issue. The orchestrator had `git push origin main` before a change to pull-request acceptance added to that issue, since I-0490 names the step and would otherwise have closed with it recorded nowhere.
- **A checkout off main warns, and holds no landing, acceptance, or publish.** flai can guess wrongly which branch is main, and a hold on a wrong guess would stop the whole board. The cost is that accepted work lands on the wrong branch until someone acts on the notice.
- **The story stayed one**, since its tasks share their files and their page.

The cause of I-0490 was that these git states had no button. S-1096 gave each one, after S-1046.

[ADR-0429](../adrs/0429-the-dashboard-puts-git-right-in-the-main-checkout-through-host-api-methods-that.md) records the first two in its Decision, points 7 and 8, and the third under its alternatives.

Sources: TH-1774, S-1096, I-0490, I-0621.
