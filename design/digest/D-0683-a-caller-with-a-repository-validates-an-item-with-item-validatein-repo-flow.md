---
id: D-0683
title: "A caller with a repository validates an item with Item.ValidateIn(repo.Flow()), which accepts the project's workflow states and the baseline's names; Item.Validate alone judges by the baseline"
kind: cause
sources: [I-0422, S-0815, I-0504, S-1016]
topics: [flai, go, code, workflow, verify, testing]
paths: [flai/internal/workitem/item.go, flai/internal/workitem/repo.go, flai/internal/check/check_items.go, flai/internal/itemedit/itemedit.go, flai/internal/itemedit/forecasts.go, flai/internal/workitem/create.go, flai/internal/workitem/workitem_test.go]
date: 2026-11-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0683 A caller with a repository validates an item with Item.ValidateIn(repo.Flow()), which accepts the project's workflow states and the baseline's names; Item.Validate alone judges by the baseline

S-0815's end-to-end test moved a story into an `integration` state its fixture workflow adds between review and done, and `flai check` refused it: `status "integration" must be one of backlog, ready, in-progress, review, done, cancelled` (I-0422). `Item.Validate` in `flai/internal/workitem/item.go` judged the status against the baseline through `isState`, while every other rule read the repository's flow. Since `flai serve`'s state job runs `flai verify --all --suite`, every story entering an added state with `runs` would have been sent back at `check`. S-0756's test never ran `flai check` on an item in its added state, so it went unseen.

S-0815's T-3660 fixed it. I-0422's remediation:

> Item.ValidateIn judges an item's status and transitions against the project's workflow, with the baseline's names, in flai check, flai edit, the forecasts, and item creation; TestValidateInTakesTheStatesOfTheProjectsWorkflow and flai/cmd/suites_e2e_test.go subtests 4 and 5 cover it.

Its narrative's Decisions (`wip/archive/agents/S-0815.md`) say why the baseline's names stay valid:

> isStateIn takes the project's states and the baseline's, since a workflow that renames the baseline's states still makes items in backlog.

So code that has a `Repo` calls `it.ValidateIn(repo.Flow())`, as `check_items.go`, `itemedit.go`, `forecasts.go`, and `create.go` do. `Item.Validate()` is `ValidateIn(baselineFlow)` and suits only an item parsed with no repository. A test of a step on an added state runs `flai check` on an item in that state. This replaces D-0628, which recorded the status check still on the baseline.

S-1016's close-out found one more caller left on the baseline. `TestRoundTripRepositoryItems` in `flai/internal/workitem/workitem_test.go` reads this repository's own items through `roundTripProblems`, which called `it.Validate()`. Once S-1015 was accepted through the `validating` state that this repository's `design/workflows/board.md` adds, its archived transition failed every close-out's integration tier (I-0504):

```text
wip/archive/kanban/stories/S-1015-*.md transitions[3].to "validating" is not a state that can be entered
```

S-1016's T-4344 passes `r.Flow()` to `roundTripProblems`, which now calls `it.ValidateIn(w)`. From its narrative (`wip/archive/agents/S-1016.md`, Decisions):

> T-4344 added at the close-out: the first close-out stopped at integration on TestRoundTripRepositoryItems, which validated S-1015's archived validating transition against the baseline workflow.

So a test that reads the repository's own items judges them against the repository's flow too, since its workflow may add states the baseline lacks.

Sources: I-0422; S-0815's narrative, § Decisions; I-0504; S-1016's narrative, § Decisions.
