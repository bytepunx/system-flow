---
id: D-0628
title: Item.Validate still checks a status against the baseline workflow, aliases included, not the repository's workflow, and Repo.Save does not validate
kind: decision
sources: [S-0737, S-0741, S-0815, I-0422]
topics: [flai, go, code]
paths: [flai/internal/workitem/item.go, flai/internal/workitem/repo.go, flai/internal/check/check_items.go]
date: 2026-11-14
status: absorbed
absorbed_by: "design/system/workflow.md#fast-suites-before-review-slow-ones-in-an-integration-state-s-0815"
asked_again: []
cited: [TH-1206, TH-1208, TH-1209, TH-1210, TH-1211, TH-1212, TH-1214, TH-1218, TH-1219]
---

# D-0628 Item.Validate still checks a status against the baseline workflow, aliases included, not the repository's workflow, and Repo.Save does not validate

No longer true since S-0815: `Item.ValidateIn(repo.Flow())` judges a status against the project's workflow, with the baseline's names, in `flai check`, `flai edit`, the forecasts, and item creation (I-0422). D-0683 holds the fact as it stands. What follows is the history.

S-0737 moved the states and transition map behind `Repo.Move` onto the workflow a `Repo` runs, but left the status check in `Item.Validate` on the baseline. Its narrative's Decisions:

> Item.Validate still checks a status against the baseline, aliases included, not against the repository's workflow. Repo.Save does not validate, so the test workflow does not need it. A later story can move Validate to the repository's workflow.

S-0741, E-0034's story for the check, moved `flai check`'s own item rules onto a state's kind. It left `workitem`'s helpers to S-0739, `Item.Validate`'s status check among them (`wip/archive/agents/S-0741.md`, § Decisions):

> What workitem gives the rules (Closed, EpicFollows, Item.Validate's status check, CancelledWith) still compares names and is S-0739's.

The status check stayed on the baseline until S-0815's T-3463 test put an item in an added `integration` state and `flai check` refused it (I-0422). T-3660 added `Item.ValidateIn`; `Item.Validate()` is now `ValidateIn(baselineFlow)`.

Sources: S-0737's narrative, `wip/archive/agents/S-0737.md`, and S-0741's narrative, `wip/archive/agents/S-0741.md`, § Decisions; S-0815's narrative, `wip/archive/agents/S-0815.md`, § Decisions; I-0422.
