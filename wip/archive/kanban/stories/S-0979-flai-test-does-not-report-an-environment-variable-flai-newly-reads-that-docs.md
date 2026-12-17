---
id: S-0979
type: story
nature: improvement
title: flai test does not report an environment variable flai newly reads that docs/operators/settings.md does not name, so it first fails in the close-out
status: done
owner: alex
created: 2026-12-17T03:27:19Z
updated: 2026-12-17T04:15:24Z
transitions:
  - to: ready
    at: 2026-12-17T03:31:51Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-17T03:31:57Z
    by: agent-S-0979
  - to: review
    at: 2026-12-17T04:13:19Z
    by: agent-S-0979
  - to: done
    at: 2026-12-17T04:15:24Z
    by: orchestrator
tags: [flai, tests]
touches: [flai/cmd/settings_doc_test.go, system-flow.yaml, flai/internal/verify/select_test.go, design/system/devex.md, design/conventions/tooling.md, design/issues/I-0498-flai-test-does-not-report-an-environment-variable-flai-newly-reads-that-docs.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2488
  priced_by: harness
  turns:
    - day: 2026-12-17
      test_runs: 8
      work: 15
  models:
    - model: claude-opus-5-5
      input: 50
      output: 22927
      cache_read: 5500133
      cache_write: 273382
      cost: 3.7458
  strategic:
    - kind: planner
      seconds: 190
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 46
          output: 1218
          cache_read: 3224280
          cache_write: 189131
          cost: 1.0289
    - kind: orchestrator
      seconds: 282
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 46
          output: 304
          cache_read: 1637884
          cache_write: 238522
          cost: 0.6743
        - model: claude-sonnet-5-5
          input: 8
          output: 61
          cache_read: 81529
          cache_write: 47220
          cost: 0.108
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: flai
    at: 2026-12-17T03:27:19Z
  value: 37.5
  by: planner-S-0979
  at: 2026-12-17T03:29:56Z
forecast:
  duration: 30m
  delivery: 2026-12-17T04:00:00Z
  basis: "Adjusted from flai's 5m (size 6): S-0592, the sibling fix to the same test and tier, took 25m in progress with four tasks; this one has three and a smaller change."
  by: planner-S-0979
  at: 2026-12-17T03:29:56Z
finalized:
  by: orchestrator
  at: 2026-12-17T03:31:47Z
---
# S-0979 flai test does not report an environment variable flai newly reads that docs/operators/settings.md does not name, so it first fails in the close-out

## Goal

This story remediates [I-0498](../../../design/issues/I-0498-flai-test-does-not-report-an-environment-variable-flai-newly-reads-that-docs.md), "flai test does not report an environment variable flai newly reads that docs/operators/settings.md does not name, so it first fails in the close-out". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0498 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0498 is closed with `flai issue close I-0498 --reason` saying what fixed it

## Tasks
- T-4147 TestSettingsIndexIsComplete checks the environment variables under -short
- T-4148 The sources the settings index's walk reads select the settings-index tier
- T-4149 The tier lists say what settings-index now checks and what selects it, and I-0498 is closed

## Notes

Cost of delay inputs set by flai from I-0498. time_lost_per_cycle 15m: 15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-16T22:27:31Z, 0.2 days before this story; under one cycle counts as one).

### Planning

Proposed solution, from the issue's one instance (S-0978 had `flai guard` read `CLAUDE_PROJECT_DIR`):

1. The environment-variable check runs under `-short`. `TestSettingsIndexIsComplete` in `flai/cmd/settings_doc_test.go` skips under `-short` ("walks the monorepo's sources"), the flag both the `go-test` and the `settings-index` tiers pass. Its cost is the walk, not the scan: `namesIn` filters files but descends into every folder, and under `flaiover/` that is 41,944 files, of which 618 lie outside `node_modules`, `.svelte-kit`, and `build`. Pruning those folders with `fs.SkipDir` leaves about 2,200 files across `flai/`, `flaiover/`, and `install.sh`, cheap enough to drop the skip. `cmd` imports nearly every flai package, so the `go-test` tier, which runs the tests of a changed package's importers, then reports a new `os.Getenv` in a package such as `flai/internal/guard` at `flai test`, as I-0498 needed.
2. The `settings-index` tier is selected by the sources the walk reads, not only by `docs/operators/settings.md` and `docs/users/flai-reference.md`: a variable read in `install.sh`, in flaiover's sources, or in a Go package `cmd` does not import (such as `flai/pilot`) selects no tier that runs the check today.
3. The tier lists in `design/conventions/tooling.md` (project additions) and `design/system/devex.md` (the test tiers row) say so, and I-0498 is closed.

Touches, and where each came from (`flai touches suggest` listed nothing, since the story declared no touches; with the touches below, no co-changed path reached a quarter of the 105 commits):

| Touch | Source |
|-------|--------|
| `flai/cmd/settings_doc_test.go` | design: the issue names `TestSettingsIndexIsComplete`; layout: its skip is there |
| `system-flow.yaml` | layout: the `settings-index` tier's `paths` |
| `flai/internal/verify/select_test.go` | layout: `TestRepositoryManifestChecksTheSettingsIndexWhenItChanges` checks that tier's selection |
| `design/conventions/tooling.md` | layout: its project addition lists what `settings-index` runs and what selects it |
| `design/system/devex.md` | layout: its test tiers row lists the same |
| `design/issues/I-0498-…md`, `design/issues/summary.md` | criteria: the issue's close |

No folder touch, and no `after`: the story reads no other story's output. `docs/operators/settings.md` is not a touch: the integration tier passes on main, so every variable the walk finds is named there today.

Figures:

- Forecast 30m, adjusted from flai's 5m. flai sized the story at 6 (2 criteria, 4 touches). S-0592, which closed I-0304 by changing the same test and adding the same tier, took 25m from in-progress to review with four tasks; this story has three and a smaller change.
- Delivery 2026-12-17T04:00:00Z: the forecast from now. It moves once the operator finalizes the draft.
- Cost of delay 37.50 USD a week, as `flai cod` gives it from the issue's input of 15m a cycle at 150 USD an hour. It stands: the instance cost a second close-out of 11m36s, which the issue's 15m covers.

### Accepted by the orchestrator

- Verified: d439548d637993bca6503d49fe46680e172f6465
- At: 2026-12-17T04:15:24Z

Verdict: the story meets both acceptance criteria, stays inside its touches, and breaks no convention.

- 1: flai/cmd/settings_doc_test.go, system-flow.yaml, flai/internal/verify/select_test.go, design/conventions/tooling.md, design/system/devex.md
- 2: design/issues/I-0498-flai-test-does-not-report-an-environment-variable-flai-newly-reads-that-docs.md, design/issues/summary.md
