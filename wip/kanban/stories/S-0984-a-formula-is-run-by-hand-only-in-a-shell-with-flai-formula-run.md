---
id: S-0984
type: story
nature: improvement
title: A formula is run by hand only in a shell, with flai formula run
status: backlog
owner: alex
created: 2026-12-17T08:26:26Z
updated: 2026-12-17T08:46:18Z
transitions: []
tags: [flai, flaiover, dashboard]
topics: [dashboard]
touches: [flai/internal/hostapi/formulas.go, flai/internal/hostapi/formulas_test.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/guard/guard_tables.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md, flaiover/src/routes/api/formulas/+server.ts, flaiover/src/routes/api/formulas/formulas.test.ts, flaiover/src/routes/formulas/+page.svelte, flaiover/src/routes/formulas/formulas.svelte.test.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, docs/users/flai.md, docs/operators/index.md, design/system/strategic-agents.md]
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
      seconds: 46
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 45
          cache_read: 313142
          cache_write: 9618
          cost: 0.116
cost_of_delay:
  inputs:
    penalty_per_week: 25
    by: orchestrator
    at: 2026-12-17T08:30:20Z
  value: 25
  by: planner-S-0984
  at: 2026-12-17T08:33:46Z
forecast:
  duration: 1h30m
  delivery: 2026-12-17T18:55:00Z
  basis: "Its own forecast of 1h30m; 14th in the pull order with an in-progress limit of 2, behind S-0987, S-0989, S-0980, S-0991, S-0981, S-0988, S-0992, S-0993, S-0986, S-0985, S-0990, S-0994, S-0241, S-0982 and S-0983."
  by: flai
  at: 2026-12-17T08:46:18Z
finalized:
  by: system-flow
  at: 2026-12-17T08:37:57Z
---
# S-0984 A formula is run by hand only in a shell, with flai formula run

## Goal

This story remediates [I-0494](../../../design/issues/I-0494-a-formula-is-run-by-hand-only-in-a-shell-with-flai-formula-run.md), "A formula is run by hand only in a shell, with flai formula run". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0494 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0494 is closed with `flai issue close I-0494 --reason` saying what fixed it

## Tasks
- T-4185 The host API lists the project's formulas and runs one with its inputs, as formula.list and formula.run
- T-4186 The dashboard's Formulas page lists the formulas and runs one with the inputs the operator gives
- T-4187 The guides and the design say a formula is run from the Formulas page, the shell list drops it, and I-0494 is closed

## Notes

### Planning

Proposed fix: two host API methods, `formula.list` (a read) and `formula.run` (a write that runs `flai formula run` with the operator's inputs), and a Formulas page at `/formulas` under the dashboard's Flow group that lists the formulas and runs one. Then the guides drop the shell row ADR-0385 asks to remove. Today the dashboard makes an instance only through Import, and flai serve only on a schedule.

Assumption, raised on the plan's thread: `formula.run` asks for no host action, as `item.new` and `import.run` do. The `formula` host action stays the consent for scheduled runs, and `flai formula run` in a shell needs none either. The alternative is to gate it behind `formula`, which would change that action's meaning.

Touches, all files, no folder:

| Touch | Source | Why |
|-------|--------|-----|
| `flai/internal/hostapi/formulas.go`, `formulas_test.go` | layout | The new methods, beside `import.go` and `images.go`, which register their own specs |
| `flai/internal/hostapi/hostapi.go` | co-change, layout | `MethodsFor` merges the reads, where `formula.list` joins |
| `flai/internal/hostapi/writes_methods.go`, `writes_test.go`, `guardreads_test.go`, `flai/internal/guard/guard_tables.go`, `flaiover/src/lib/server/agent.ts`, `design/system/flai-cli.md` | design (D-0612) | The lists every new host method joins; `writes_test.go` also pins that no method is named `formula.*` |
| `flaiover/src/routes/api/formulas/+server.ts`, `formulas.test.ts` | layout | The route, as `api/analyzer` and `api/roles/[name]` |
| `flaiover/src/routes/formulas/+page.svelte`, `formulas.svelte.test.ts` | layout | The page |
| `flaiover/src/lib/sitemenu.ts`, `sitemenu.test.ts` | layout | The Flow group's link |
| `design/system/flaiover-dashboard.md` | design | Views and the Writes routes, which `design-routes.test.ts` reads |
| `docs/operators/index.md` | design (ADR-0385) | The shell list's row and the formula section |
| `docs/users/flaiover.md`, `docs/users/flai.md` | design | The page and the starters of a formula |
| `design/system/strategic-agents.md` | design | The table of what starts a formula |

`flai touches suggest` listed `docs/users/flai-reference.md`, `docs/operators/settings.md`, and `flai/internal/hostapi/writes.go` among frequent co-changes. None is kept: the story adds no flag, no setting, and no change to the write runner. `design/issues/I-0494-…` changes only through `flai issue close`, in a folder flai writes, so it is no touch.

Forecast: `flai forecast` gave 43m (115 s a unit of size, size 22, over 232 large-band improvement stories). I set 1h30m. The story spans Go, a new Svelte page, and four documents in three layers. Its close-out runs the integration, smoke, and flaiover tiers, and S-0979's close-out alone took 15m33s on flai alone. Delivery moves by the same 47m, to 2026-12-17T12:21:00Z.

Cost of delay: the orchestrator set `penalty_per_week: 25` on TH-1505, as I recommended: operator friction, count 1, no story blocked. `flai cod` works out 25 USD a week, written as it stands.

No `after`: the story reads no other open story's output.
