---
id: T-4185
type: task
nature: feature
title: The host API lists the project's formulas and runs one with its inputs, as formula.list and formula.run
status: done
parent: S-0984
owner: alex
created: 2026-12-17T08:32:57Z
updated: 2026-12-17T15:41:56Z
transitions:
  - to: ready
    at: 2026-12-17T15:16:08Z
    by: agent-S-0984
  - to: in-progress
    at: 2026-12-17T15:16:08Z
    by: agent-S-0984
  - to: done
    at: 2026-12-17T15:41:56Z
    by: agent-S-0984
stream: S-0984
tags: [flai]
touches: [flai/internal/hostapi/formulas.go, flai/internal/hostapi/formulas_test.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/guard/guard_tables.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md]
usage:
  source: log
  seconds: 1548
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 129
      output: 38409
      cache_read: 10285074
      cache_write: 297562
      cost: 4.5554
---
# T-4185 The host API lists the project's formulas and runs one with its inputs, as formula.list and formula.run

## Work

Add two host API methods in a new `flai/internal/hostapi/formulas.go`, so that the dashboard can do what `flai formula list`, `show`, and `run` do in a shell (I-0494, ADR-0385).

- `formula.list`, a read under no host action. It answers each formula `formulas.Load` finds: its name, title, description, nature, inputs (name, description, default, required), and steps (id, title, kind), with each formula's `flai check` findings so that the page can say why one cannot run. Register it where the reads are merged in `MethodsFor` (`hostapi.go`), and add it to `guard.HostAPIReads` in `flai/internal/guard/guard_tables.go`: it reads files and runs no program (D-0538).
- `formula.run`, a write under no host action, as `item.new` and `import.run` are. Its spec builds `formula run <name> --input=<name>=<value>... [--epic=E-nnnn] [--ready] --autocommit --trailer=<Trailer> --json`, as `roleRunArgs` builds a role's inputs, so `flai formula run` keeps every refusal it has (a missing, undeclared, or malformed input, a formula with a finding, a control character). Exit 4 is `Refused`. Answer the `formulaRunResult`: the story, its tasks, its status, and the commit. Give it a `describe` for the journal. Register it through `writes_methods.go`.
- Join the lists every new method joins (D-0612): `writes_test.go`'s `good` and `refused` tables, `guardreads_test.go`'s `hostAPIWrites` for `formula.run` with its reason, `REQUIRED_METHODS` in `flaiover/src/lib/server/agent.ts`, which `contract_test.go` checks, and the `flai hostapi` row of `design/system/flai-cli.md`.
- `TestTheFormulaActionIsSeenAndOffByDefault` in `writes_test.go` fails on any method named `formula.*`. Change it to pin what it means: no method asks for the `formula` action, which stays the schedule's alone.
- Tests in `formulas_test.go`: the list answers a fixture formula's inputs and steps; a run with its inputs makes the story and one task per step, committed; a run missing a required input is refused and writes nothing; `--ready` moves the story to ready.

This task waits for none: it is the first layer.

## Done when

- `flai hostapi formula.list` and `flai hostapi formula.run` answer as above, and their tests pass.
- `flai test` passes on the changed paths, `contract_test.go` and `guardreads_test.go` included.

## Notes
