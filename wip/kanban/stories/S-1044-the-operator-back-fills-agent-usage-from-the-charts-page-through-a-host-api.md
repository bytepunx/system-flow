---
id: S-1044
type: story
nature: improvement
title: The operator back-fills agent usage from the charts page, through a host API method, in place of flai serve agent usage --all --write
status: backlog
parent: E-0043
owner: alex
created: 2026-12-23T04:01:22Z
updated: 2026-12-23T04:25:38Z
transitions: []
tags: [cli, dashboard]
topics: [dashboard, planning]
touches: [flai/internal/hostapi/usage.go, flai/internal/hostapi/usage_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/contract_test.go, "flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts", docs/users/flai-reference.md, docs/users/flaiover.md]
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
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 24
          cache_read: 107006
          cache_write: 14805
          cost: 0.0456
forecast:
  duration: 45m
  delivery: 2026-12-25T20:22:00Z
  basis: "Raised from flai forecast's 26m: a detached host method recorded by S-1031's run record, a charts page button that reloads the chart, and docs."
  by: system-flow
  at: 2026-12-23T04:12:34Z
finalized:
  by: alex
  at: 2026-12-23T04:25:38Z
---
# S-1044 The operator back-fills agent usage from the charts page, through a host API method, in place of flai serve agent usage --all --write

## Goal

When a chart lacks the usage of past stories, the charts page tells the operator to run `flai serve agent usage --all --write` on the host. A host API method runs it (`serve.Measure` in `flai/internal/serve/usage.go`), and the page draws **Measure usage**. The run has no status of its own, so the button follows it through the run record S-1031 adds, and the chart reloads when the run ends.

## Acceptance criteria

- [ ] A host API write method, such as `usage.measure`, back-fills agent usage for every story as `flai serve agent usage --all --write` does (`flai/cmd/serve_usage.go`). It is registered with the host action S-1030 decides, refused while it is off, and runs detached, since it can take minutes.
- [ ] The charts page (`routes/charts/[kind]`) draws **Measure usage** with S-1032's `Actions.svelte` where it named the command. The button follows the run through the run record, and the chart reloads once it passes.
- [ ] Tests cover the method, refused and run, and the page's button through to the reload.
- [ ] `docs/users/flai-reference.md` lists the method, and `docs/users/flaiover.md` the button.

## Tasks
- T-4443 A host API method back-fills agent usage for every story, detached, behind the host action S-1030 names
- T-4444 The charts page draws Measure usage, follows the run, and reloads the chart once it passes
- T-4445 The flai reference lists the usage method and the dashboard guide its button

## Notes

One of the epic's proposed story 5.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/hostapi/usage.go`, `usage_test.go` (new), `writes_methods.go`, `contract_test.go` | Criterion 1. Layout: a write spec's `build` runs the flai command, and `detachTimeout` lets a run outlive its request, as `checks.run` does. |
| `flaiover/src/routes/charts/[kind]/+page.svelte`, `charts.svelte.test.ts` | Criterion 2. S-1038 changes the same page; a trial merge judges it. |
| `docs/users/flai-reference.md`, `docs/users/flaiover.md` | Criterion 4. |

Not taken: `docs/users/flai.md` (37%), `design/system/flaiover-dashboard.md` (35%), and `design/system/flai-cli.md` (33%). Their co-change comes through `writes_methods.go`, which every host method changes. No folder touch.

`after`:

- S-1031: this story reads its run record, which follows a method with no status of its own.
- S-1032: this story reads its `Actions.svelte` and `/api/actions` route, for the charts page's button.

Figures:

- Forecast 45m, raised from `flai forecast`'s 26m. A detached run followed through the run record, and a chart reloaded after it, are more than the size counts.
- Cost of delay: waiting for the epic's input on TH-1580.
