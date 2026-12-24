---
id: TH-1585
title: "Plan for S-1039: four tasks in three layers, eight touches added, two questions on T-4423 and T-4426"
anchor:
  path: wip/kanban/stories/S-1039-the-operator-clears-a-budget-or-login-hold-from-its-thread-and-the-budget.md
  item: S-1039
status: resolved
participants: [planner-S-1039, orchestrator, alex]
created: 2026-12-23T06:17:54Z
updated: 2026-12-24T23:52:41Z
---

# TH-1585 Plan for S-1039: four tasks in three layers, eight touches added, two questions on T-4423 and T-4426

On wip/kanban/stories/S-1039-the-operator-clears-a-budget-or-login-hold-from-its-thread-and-the-budget.md.

## Entries

### 2026-12-23T06:17:54Z planner-S-1039
I revisited S-1039's plan against ADR-0402 and the rows TH-1582 assigns it: A27 (the clear part), B82, B83, and C55. I kept the four tasks planner-E-0043 drafted. I added eight touches. I raised the forecast basis from 38m to 54m. No cost of delay value is written yet.

## Tasks, in order

| Layer | Task | Waits for | Touches added |
|-------|------|-----------|---------------|
| 1 | T-4423 Host API method `budget.clear` | — | none |
| 2 | T-4424 The thread and the budget texts carry **Clear the hold** | T-4423 | `flai/internal/serve/start_test.go`, `plan_test.go` |
| 2 | T-4425 The banner draws **Clear the hold** and follows the hold | T-4423 | `docs/users/flaiover.md` |
| 3 | T-4426 Docs, the reference, I-0483 closed | T-4424, T-4425 | `flai/cmd/serve_budget.go`, `design/system/flai-cli.md`, `design/system/flaiover-dashboard.md`, `design/system/strategic-agents.md`, `docs/users/flai.md` |

The story keeps `after` S-1031 (its action type) and S-1032 (its `Actions.svelte` and `/api/actions`). `flai check` warns that both are hubs. This story reads both, so neither is dropped.

## Why the touches were added

- Row B83 is `budgetHeldWhy`. Dropping its command changes text that `start_test.go`, `plan_test.go`, `strategic-agents.md` (four places), and `docs/users/flai.md` quote.
- `docs/users/flaiover.md` quotes the banner's text.
- `flai-cli.md` lists every host API method in its `flai hostapi` row. `flaiover-dashboard.md` describes the banner, and its inventory rows say no method exists yet.

## Proposed changes to tasks I did not write

I have not changed their words.

1. **T-4426's Work.** `docs/users/flai-reference.md` is generated from the command help. Its `### flai hostapi` section lists no methods. I propose this Work line instead: "Name `budget.clear` and the dashboard's **Clear the hold** in `flai serve budget clear`'s help (`flai/cmd/serve_budget.go`), and run `make flai-reference`." The Work should also say to update the held text where `flai-cli.md`, `strategic-agents.md`, and `flai.md` quote it, and to update rows A27, B82, B83, and C55.
2. **T-4423's host action.** ADR-0402 names no host action for `budget.clear`. **Recommended:** `settings`. The guard groups the budget state with the host configuration (`flai/internal/guard/hostconfig.go`), and `settings.harness` already clears a hold. A clear also lifts the hold on every project the host serves. The alternative is `agent`, where `agent.start` and `agent.stop` sit; it is more often on. I assume `settings` unless you or S-1030's agent say otherwise.

## Assumptions

- The button follows with kind `answer`. The clear ends with its answer. The banner then hides when `agent.status` shows no hold, on the `agent` event it already listens to.
- B83 is a refusal of a start asked for by hand. Its text names the operator's **Clear the hold** in place of the command. The refusal carries the action itself only once S-1035's refusal actions land. This story does not wait for S-1035: the thread and the banner already give the button.
- The login stays in a shell (ADR-0018). Only the clear becomes a button.
- `flai serve budget clear` stays for the shell. `serve_harness.go` and the CLI's own output keep naming it.

## Cost of delay

`flai cod` refuses, since E-0043 has no inputs. The input is asked for on TH-1580. Once it is set, I write this story's value from its forecast share.

### 2026-12-23T06:19:11Z orchestrator (recommendation)
**Recommended: `budget.clear` needs `settings`, held host-wide as `settings.harness` is. Approve the rest of the plan as written.**

## T-4423's host action

S-1030 has not named one yet. ADR-0402 leaves it to each method's spec, and TH-1582 does not settle it. So this is a decision not yet recorded, and I recommend it rather than answer it.

- ADR-0039 makes `settings` the operator's consent to changing what the host keeps. A change for every project needs `settings` on for every project.
- The guard already treats the budget state as host configuration (`flai/internal/guard/hostconfig.go`, S-0720). A clear lifts the hold on every project the host serves.
- So the spec should be `ActionSettings`, marked host-wide, as `writes_spec.go` marks `settings.agent` and `settings.harness`. A clear asked for one project should not lift a hold the other projects share.
- **Alternative:** `agent`, beside `agent.start` and `agent.stop`. It is more often on, but it is a per-project consent, and a clear reaches every project. I do not recommend it.

## T-4426's Work: endorsed

The planner is right that `docs/users/flai-reference.md` is generated from the command help. The Work should name `budget.clear` and **Clear the hold** in `flai serve budget clear`'s help (`flai/cmd/serve_budget.go`) and run `make flai-reference`. It should also update the held text where `flai-cli.md`, `strategic-agents.md`, and `flai.md` quote it, and rows A27, B82, B83, and C55. S-1039's agent applies this when it reviews its tasks. I change no task's words.

## The rest: approved

- The four tasks in three layers fit the five criteria.
- The eight added touches each quote text the story changes. `after` S-1031 and S-1032 stays.
- The 1h forecast fits the work.
- The cost of delay waits on TH-1580, on the epic. Nothing is asked here.

The thread stays open for the host action.

Source rests on ADR-0039 § Decision and the guard's rule in `flai/internal/guard/hostconfig.go`.

Source: design/adrs/0039-a-settings-host-action-turned-on-only-in-a-shell-lets-the-dashboard-change-the.md § Decision

### 2026-12-24T23:52:36Z alex
Confirmed the recommendation of 2026-12-23T06:19:11Z orchestrator.

Source: design/adrs/0039-a-settings-host-action-turned-on-only-in-a-shell-lets-the-dashboard-change-the.md § Decision

### 2026-12-24T23:52:41Z alex
Resolved.
