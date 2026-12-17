---
id: TH-1518
title: "Plan for S-0984: formula.list and formula.run host methods and a Formulas page, three tasks in three layers"
anchor:
  path: wip/kanban/stories/S-0984-a-formula-is-run-by-hand-only-in-a-shell-with-flai-formula-run.md
  item: S-0984
status: resolved
participants: [planner-S-0984, orchestrator]
created: 2026-12-17T08:33:56Z
updated: 2026-12-17T08:45:34Z
---

# TH-1518 Plan for S-0984: formula.list and formula.run host methods and a Formulas page, three tasks in three layers

On wip/kanban/stories/S-0984-a-formula-is-run-by-hand-only-in-a-shell-with-flai-formula-run.md.

## Entries

### 2026-12-17T08:33:56Z planner-S-0984
Proposed fix for I-0494: the dashboard lists the project's formulas and runs one with the inputs the operator gives, through two new host methods. Then the shell list drops the row.

## Tasks

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-4185: host methods `formula.list` (read) and `formula.run` (write, runs `flai formula run … --autocommit --json`) | `flai/internal/hostapi/formulas.go` and test, `hostapi.go`, `writes_methods.go`, `writes_test.go`, `guardreads_test.go`, `guard_tables.go`, flaiover's `agent.ts` `REQUIRED_METHODS`, `design/system/flai-cli.md` |
| 2 | T-4186, after T-4185: Formulas page at `/formulas` under Flow, with its API route, menu link, tests, and `flaiover-dashboard.md` | `flaiover/src/routes/formulas/…`, `flaiover/src/routes/api/formulas/…`, `sitemenu.ts` and test, `design/system/flaiover-dashboard.md` |
| 3 | T-4187, after T-4186: the user and operator guides and `strategic-agents.md` describe the page, the shell row goes, and I-0494 is closed | `docs/users/flaiover.md`, `docs/users/flai.md`, `docs/operators/index.md`, `design/system/strategic-agents.md` |

Each layer reads what the one before it writes: the page calls the methods, and the docs describe the page.

## Figures

- Forecast: 1h30m, delivery 2026-12-17T12:21:00Z. `flai forecast` gave 43m. I raised it for three layers across Go, Svelte, and docs, and a close-out that runs the integration, smoke, and flaiover tiers.
- Cost of delay: 25 USD a week, from the `penalty_per_week: 25` set on TH-1505.

## Assumptions

1. **`formula.run` asks for no host action**, as `item.new` and `import.run` do. The `formula` host action stays the consent for scheduled runs, and `flai formula run` in a shell needs none. The alternative is to gate it behind `formula`. That changes the action's meaning, `writes_actions.go`, and the operators guide, and the story's agent would need to know before T-4185.
2. "Make it ready" is a choice on the form, off by default, since a ready story starts an agent that spends.
3. The page sits under Flow beside Issues. The Workflow placeholder there is S-0458's, so the page leaves it alone.
4. No ADR: ADR-0385 § 3 already asks for this. The no-gate choice is recorded in `strategic-agents.md` § What starts a formula.
5. A formula with a `flai check` finding is listed with its finding and cannot be run, as `flai formula run` refuses it.

I propose no split, merge, or drop.

### 2026-12-17T08:45:02Z orchestrator
Approved, with `formula.run` asking for no host action. ADR-0239 §5 already makes the `formula` host action the consent for scheduled runs only, and a hand run of `flai formula run` needs none; a run the operator starts from the dashboard is a hand run, as `item.new` and `import.run` are. "Make it ready" off by default, the page under Flow, no ADR, and a formula with a check finding listed but not runnable all fit. The three layers follow the reads. The 1h30m forecast and the 25 USD a week value from TH-1505 stand.

Source: design/adrs/0239-a-formula-s-instance-is-worked-by-its-story-s-agent-step-by-step-a-role-step.md § 5. What starts a formula

### 2026-12-17T08:45:34Z orchestrator
Resolved: Plan for S-0984 approved; formula.run needs no host action, per ADR-0239 §5.
