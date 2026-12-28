---
id: S-1039
type: story
nature: improvement
title: The operator clears a budget or login hold from its thread and the budget banner, through a host API method, in place of flai serve budget clear
status: done
parent: E-0043
owner: alex
created: 2026-12-23T03:58:44Z
updated: 2026-12-24T23:54:31Z
transitions:
  - to: ready
    at: 2026-12-24T16:28:13Z
    by: alex
  - to: in-progress
    at: 2026-12-24T21:12:12Z
    by: agent-S-1039
  - to: review
    at: 2026-12-24T23:14:16Z
    by: agent-S-1039
  - to: validate
    at: 2026-12-24T23:53:24Z
    by: flai
  - to: done
    at: 2026-12-24T23:54:31Z
    by: alex
tags: [cli, dashboard]
topics: [dashboard, agents]
touches: [flai/internal/hostapi/budget.go, flai/internal/hostapi/budget_test.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/budget_thread.go, flai/internal/serve/budget_thread_test.go, flai/internal/serve/budget.go, flai/internal/serve/budget_test.go, flai/internal/serve/start_test.go, flai/internal/serve/plan_test.go, flai/cmd/serve_budget.go, flaiover/src/lib/components/BudgetBanner.svelte, flaiover/src/lib/components/BudgetBanner.svelte.test.ts, docs/operators/index.md, docs/users/flai-reference.md, docs/users/flaiover.md, docs/users/flai.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/strategic-agents.md, design/issues/I-0483-a-budget-or-login-hold-is-cleared-early-only-in-a-shell-with-flai-serve-budget.md, design/issues/summary.md, flai/cmd/serve_budget_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/action_spec.go, flai/internal/hostapi/guardreads_test.go, flaiover/src/lib/server/agent.ts, design/issues/I-0541-testchecksrunjobwaitsforafailingrun-panics-when-servekluster-s-goroutine.md]
after: [S-1031, S-1032]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 7337
  priced_by: harness
  turns:
    - day: 2026-12-24
      ceremony: 1
      work: 121
  subagents:
    - type: general-purpose
      runs: 4
      calls: 126
      cost: 4.5484
      last: 2026-12-24T22:22:37Z
  models:
    - model: claude-opus-5-5
      input: 524
      output: 123056
      cache_read: 41631850
      cache_write: 1101685
      cost: 17.2917
  strategic:
    - kind: planner
      seconds: 765
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 88
          output: 23275
          cache_read: 4421133
          cache_write: 119069
          cost: 2.3026
    - kind: orchestrator
      seconds: 75
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 31
          output: 200
          cache_read: 993463
          cache_write: 136312
          cost: 0.4236
        - model: claude-opus-5-6
          input: 1
          output: 5
          cache_read: 39387
          cache_write: 11969
          cost: 0.0461
forecast:
  duration: 1h
  delivery: 2026-12-24T22:31:00Z
  basis: "Its own forecast of 1h; 3rd in the pull order with an in-progress limit of 4, behind S-1014, S-0241 and S-1036."
  by: flai
  at: 2026-12-24T21:10:20Z
finalized:
  by: alex
  at: 2026-12-23T04:25:26Z
---
# S-1039 The operator clears a budget or login hold from its thread and the budget banner, through a host API method, in place of flai serve budget clear

## Goal

A budget or login hold that the operator wants to end early is cleared with a button: on the thread flai serve writes about the hold, and on the board's budget banner. Today both tell the operator to run `flai serve budget clear <provider>` on the host ([I-0483](../../../design/issues/I-0483-a-budget-or-login-hold-is-cleared-early-only-in-a-shell-with-flai-serve-budget.md)). A new host API method runs it, behind the host action S-1030 names for it, and the button follows the hold until it is gone.

## Acceptance criteria

- [x] A host API write method, such as `budget.clear`, clears the hold of one provider, or all, as `flai serve budget clear` does (`Dir.ClearBudgets` in `flai/internal/serve/budget.go`). It is registered with the host action S-1030 decides, and refused while that action is off.
- [x] The hold's thread (`flai/internal/serve/budget_thread.go`) and the texts `BudgetClearCommand` builds (`flai/internal/serve/budget.go`) carry the method as an action, labelled **Clear the hold**. The operator's words name no command.
- [x] `BudgetBanner.svelte` draws **Clear the hold** with S-1032's `Actions.svelte` in place of `flai serve budget clear <provider>`. After the click, the banner follows the hold until it is gone, as S-1030 decides it is followed.
- [x] Tests cover the method, refused and run; the thread's action; and the banner's button.
- [x] The operators guide's shell list drops the row for I-0483. `docs/users/flai-reference.md` lists the method. I-0483 is closed with this story.

## Tasks
- T-4423 A host API method clears a budget or login hold, behind the host action S-1030 names
- T-4424 The hold's thread and the budget texts carry Clear the hold in place of flai serve budget clear
- T-4425 The budget banner draws Clear the hold and follows the hold until it is gone
- T-4426 The operators guide drops I-0483's shell row, the flai reference lists the method, and I-0483 is closed

## Notes

One of the epic's proposed story 5, one story per new method.

### Planning

Revisited by planner-S-1039 on 2026-12-23. It checked the plan against ADR-0402 and the inventory rows S-1030's branch assigns to this story (TH-1582 group 3): A27 (the clear part), B82, B83, and C55.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/hostapi/budget.go`, `budget_test.go` (new), `writes_methods.go`, `contract_test.go` | Declared. Criterion 1. Layout: a write spec's `build` runs a flai command, and `writeMethods` merges the spec lists. D-0612 names `contract_test.go` for a new method. |
| `flai/internal/serve/budget_thread.go`, `budget.go`, and their tests | Declared. Criterion 2. Rows A27 (`loginThreadText`), B82 (`budgetUnparsed.Error`), and B83 (`budgetHeldWhy`). |
| `flai/internal/serve/start_test.go`, `plan_test.go` | Layout, added. `flai touches suggest --refs "budget clear"`: both assert `budgetHeldWhy`'s text, which row B83 changes. |
| `flaiover/src/lib/components/BudgetBanner.svelte` and its test | Declared. Criterion 3, row C55. The button posts through S-1032's `/api/actions` route, so no route of its own is needed. |
| `docs/users/flaiover.md` | Design, added. It quotes the banner's text, which criterion 3 changes. |
| `docs/operators/index.md`, the I-0483 file, `design/issues/summary.md` | Declared. Criterion 5. |
| `docs/users/flai-reference.md`, `flai/cmd/serve_budget.go` | Declared, and added. The reference is generated from the command help (`make flai-reference`), so it names the method only once `flai serve budget clear`'s help does. |
| `design/system/flai-cli.md` | Design, added. Its `flai hostapi` row lists every method; it also says `budgetUnparsed` names the command. |
| `design/system/flaiover-dashboard.md` | Design, added. Its § Out of budget describes the banner, and its inventory rows A27, B82, B83, and C55 say no method exists yet. |
| `design/system/strategic-agents.md`, `docs/users/flai.md` | Design, added. `--refs "budget clear"`: they quote `budgetHeldWhy`'s text, four times and once. |

Not taken:

- `flai/cmd/serve_harness.go`, which names `BudgetClearCommand`: it warns of a clear in a shell command's output, where the command stays.
- `flai/internal/guard/hostconfig.go`: the guard keeps refusing `flai serve budget clear` to agents. The host API runs it in flai serve's own process, which the guard does not hold.
- `flai/internal/serve/notify_test.go`: the clear's `why` from the shell command stays as it is. The method gives its own `why`.

No folder touch.

`after`:

- S-1031: this story reads its action type in `flai/internal/actions`, for the thread's action.
- S-1032: this story reads its `Actions.svelte` and `/api/actions` route, for the banner's button.

Figures:

- Forecast 1h, raised from `flai forecast`'s 54m (size 27: 5 criteria, 22 touches). The work is a host method, a thread action, a banner button, and an issue closed. S-1020, a page with its route, took about 1h of agent time. The eight added touches quote one message, so they add little.
- Cost of delay: none yet. `flai cod` refuses, since neither this story nor E-0043 has inputs. The input is asked for on TH-1580, on the epic.
- 2026-12-24T23:53:24Z: moved to validate: approved by alex at 2026-12-24T23:52:47Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
