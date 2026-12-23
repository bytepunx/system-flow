---
id: S-1039
type: story
nature: improvement
title: The operator clears a budget or login hold from its thread and the budget banner, through a host API method, in place of flai serve budget clear
status: backlog
parent: E-0043
owner: alex
created: 2026-12-23T03:58:44Z
updated: 2026-12-23T04:25:26Z
transitions: []
tags: [cli, dashboard]
topics: [dashboard, agents]
touches: [flai/internal/hostapi/budget.go, flai/internal/hostapi/budget_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/budget_thread.go, flai/internal/serve/budget_thread_test.go, flai/internal/serve/budget.go, flai/internal/serve/budget_test.go, flaiover/src/lib/components/BudgetBanner.svelte, flaiover/src/lib/components/BudgetBanner.svelte.test.ts, docs/operators/index.md, docs/users/flai-reference.md, design/issues/I-0483-a-budget-or-login-hold-is-cleared-early-only-in-a-shell-with-flai-serve-budget.md, design/issues/summary.md]
after: [S-1031, S-1032]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 18
          cache_read: 115390
          cache_write: 17901
          cost: 0.0499
forecast:
  duration: 1h
  delivery: 2026-12-25T18:04:00Z
  basis: "Raised from flai forecast's 38m: a host method, a thread action, a banner button, docs, and an issue closed, as S-1020's page with its route took about 1h."
  by: system-flow
  at: 2026-12-23T04:12:28Z
finalized:
  by: alex
  at: 2026-12-23T04:25:26Z
---
# S-1039 The operator clears a budget or login hold from its thread and the budget banner, through a host API method, in place of flai serve budget clear

## Goal

A budget or login hold that the operator wants to end early is cleared with a button: on the thread flai serve writes about the hold, and on the board's budget banner. Today both tell the operator to run `flai serve budget clear <provider>` on the host ([I-0483](../../../design/issues/I-0483-a-budget-or-login-hold-is-cleared-early-only-in-a-shell-with-flai-serve-budget.md)). A new host API method runs it, behind the host action S-1030 names for it, and the button follows the hold until it is gone.

## Acceptance criteria

- [ ] A host API write method, such as `budget.clear`, clears the hold of one provider, or all, as `flai serve budget clear` does (`Dir.ClearBudgets` in `flai/internal/serve/budget.go`). It is registered with the host action S-1030 decides, and refused while that action is off.
- [ ] The hold's thread (`flai/internal/serve/budget_thread.go`) and the texts `BudgetClearCommand` builds (`flai/internal/serve/budget.go`) carry the method as an action, labelled **Clear the hold**. The operator's words name no command.
- [ ] `BudgetBanner.svelte` draws **Clear the hold** with S-1032's `Actions.svelte` in place of `flai serve budget clear <provider>`. After the click, the banner follows the hold until it is gone, as S-1030 decides it is followed.
- [ ] Tests cover the method, refused and run; the thread's action; and the banner's button.
- [ ] The operators guide's shell list drops the row for I-0483. `docs/users/flai-reference.md` lists the method. I-0483 is closed with this story.

## Tasks
- T-4423 A host API method clears a budget or login hold, behind the host action S-1030 names
- T-4424 The hold's thread and the budget texts carry Clear the hold in place of flai serve budget clear
- T-4425 The budget banner draws Clear the hold and follows the hold until it is gone
- T-4426 The operators guide drops I-0483's shell row, the flai reference lists the method, and I-0483 is closed

## Notes

One of the epic's proposed story 5, one story per new method.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/hostapi/budget.go`, `budget_test.go` (new), `writes_methods.go`, `contract_test.go` | Criterion 1. Layout: a write spec's `build` runs a flai command, and `writeMethods` merges the spec lists. D-0612 names `contract_test.go` for a new method. |
| `flai/internal/serve/budget_thread.go`, `budget.go`, and their tests | Criterion 2. Layout: the hold's thread and `BudgetClearCommand`. |
| `flaiover/src/lib/components/BudgetBanner.svelte` and its test | Criterion 3. The button posts through S-1032's `/api/actions` route, so no route of its own is needed. |
| `docs/operators/index.md`, `docs/users/flai-reference.md`, the I-0483 file, `design/issues/summary.md` | Criterion 5. |

Not taken: `docs/users/flai.md` (18%) and `design/system/flai-cli.md` (16%), weak co-change for one method. No folder touch.

`after`:

- S-1031: this story reads its action type, for the thread's action.
- S-1032: this story reads its `Actions.svelte` and `/api/actions` route, for the banner's button.

Figures:

- Forecast 1h, raised from `flai forecast`'s 38m. The work is a host method, a thread action, a banner button, docs, and an issue closed. S-1020, a page with its route, took about 1h of agent time.
- Cost of delay: waiting for the epic's input on TH-1580.
