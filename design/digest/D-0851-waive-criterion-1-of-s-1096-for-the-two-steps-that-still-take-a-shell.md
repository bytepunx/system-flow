---
id: D-0851
title: "Waive criterion 1 of S-1096 for the two steps that still take a shell: Recommended: waive criterion 1 with the button on this thread, and confirm TH-1774"
kind: answer
sources: [TH-1818, S-1096, I-0621]
topics: [review, acceptance, dashboard, git]
paths: [design/system/workflow.md, docs/operators/index.md]
date: 2026-12-31
status: absorbed
absorbed_by: "design/conventions/work-management.md#rules"
asked_again: []
cited: []
---

# D-0851 Waive criterion 1 of S-1096 for the two steps that still take a shell: Recommended: waive criterion 1 with the button on this thread, and confirm TH-1774

S-1096's criterion 1 asked that what I-0490 describes no longer occur. Two of its steps still take a shell: pushing main before a change to pull-request acceptance, and a merge of the remote's commits that conflicts. The agent left the criterion unticked and asked on TH-1818, although [I-0621](../issues/I-0621-git-clean-up-after-a-step-flai-could-not-finish-and-a-push-of-main-outside-a.md) already recorded both steps.

The orchestrator recommended the waiver, and said that confirming its reply would not waive the criterion, since only the button does. The operator, alex, confirmed at 2026-12-31T18:00:07Z, and answered "done" at 18:01:17Z once the waiver was made.

So a criterion met only in part is not ticked on the strength of an issue filed for the rest. The operator waives the part, with the button or `flai criteria waive`, and a confirmed recommendation is not a waiver. `design/conventions/work-management.md` and `design/system/workflow.md` § A criterion the operator waives say the same. ADR-0429, Decision, point 8 lists the steps that stay in a shell.

Sources: TH-1818, S-1096, I-0621.
