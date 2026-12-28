---
id: D-0797
title: "Plan for S-1039: four tasks in three layers, eight touches added, two questions on T-4423 and T-4426: Recommended: `budget.clear` needs `settings`, held host-wide as `settings.harness` is"
kind: answer
sources: [TH-1585]
topics: [dashboard, agents, flai, cli, go, flaiover, sveltekit, code, all]
paths: [flai/internal/hostapi/budget.go, flai/internal/hostapi/budget_test.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/budget_thread.go, flai/internal/serve/budget_thread_test.go, flai/internal/serve/budget.go, flai/internal/serve/budget_test.go, flai/internal/serve/start_test.go, flai/internal/serve/plan_test.go, flai/cmd/serve_budget.go, flaiover/src/lib/components/BudgetBanner.svelte, flaiover/src/lib/components/BudgetBanner.svelte.test.ts, docs/operators/index.md, docs/users/flai-reference.md, docs/users/flaiover.md, docs/users/flai.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/strategic-agents.md, design/issues/I-0483-a-budget-or-login-hold-is-cleared-early-only-in-a-shell-with-flai-serve-budget.md, design/issues/summary.md, flai/cmd/serve_budget_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/action_spec.go, flai/internal/hostapi/guardreads_test.go, flaiover/src/lib/server/agent.ts, design/issues/I-0541-testchecksrunjobwaitsforafailingrun-panics-when-servekluster-s-goroutine.md]
date: 2026-12-24
status: absorbed
absorbed_by: "design/system/flai-cli.md#the-hosts-budget-state"
asked_again: []
cited: []
---

# D-0797 Plan for S-1039: four tasks in three layers, eight touches added, two questions on T-4423 and T-4426: Recommended: `budget.clear` needs `settings`, held host-wide as `settings.harness` is

The operator, alex, answered TH-1585 at 2026-12-24T23:52:36Z.

What was asked:

```text
I revisited S-1039's plan against ADR-0402 and the rows TH-1582 assigns it: A27 (the clear part), B82, B83, and C55. I kept the four tasks planner-E-0043 drafted. I added eight touches. I raised the forecast basis from 38m to 54m. No cost of delay value is written yet.
```

The answer:

```text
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
```

Source: TH-1585.
