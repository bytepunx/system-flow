---
id: S-1045
type: story
nature: improvement
title: The operator starts a project's design system from the design page, through a host API method, in place of flai design init
status: backlog
parent: E-0043
owner: alex
created: 2026-12-23T04:01:45Z
updated: 2026-12-23T04:25:40Z
transitions: []
tags: [cli, dashboard]
topics: [dashboard, design]
touches: [flai/internal/hostapi/design.go, flai/internal/hostapi/design_test.go, flai/internal/hostapi/contract_test.go, flaiover/src/routes/design/+page.svelte, flaiover/src/routes/design/design.svelte.test.ts, docs/users/flai-reference.md, docs/users/flaiover.md]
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
      seconds: 5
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
  delivery: 2026-12-25T21:07:00Z
  basis: "Raised from flai forecast's 24m: a host method that writes and commits files on main, a design page button, and docs."
  by: system-flow
  at: 2026-12-23T04:12:36Z
finalized:
  by: alex
  at: 2026-12-23T04:25:40Z
---
# S-1045 The operator starts a project's design system from the design page, through a host API method, in place of flai design init

## Goal

A project with no design system yet sees, on the design page, "run `flai design init`" on the host. A host API method runs it (`flai/cmd/design.go`), writing the starter tokens, stylesheet, and guidance on the main branch as the command does. The page draws **Start the design system**, follows the run, and shows the design system once it exists.

## Acceptance criteria

- [ ] A host API write method, such as `design.init`, does what `flai design init` does (`writeNewFiles`, `initStylesheet`, and `starterGuidance` in `flai/cmd/design.go`), committing as the dashboard's other writes do. It is registered beside the design reads in `flai/internal/hostapi/design.go`, with the host action S-1030 decides, and refused when the design system exists already.
- [ ] The design page (`routes/design`) draws **Start the design system** with S-1032's `Actions.svelte` where it named the command, and shows the design system once the run passes.
- [ ] Tests cover the method, refused and run, and the page's button.
- [ ] `docs/users/flai-reference.md` lists the method, and `docs/users/flaiover.md` the button.

## Tasks
- T-4446 A host API method starts the design system as flai design init does, refused when one exists
- T-4447 The design page draws Start the design system and shows it once the run passes
- T-4448 The flai reference lists the design init method and the dashboard guide its button

## Notes

One of the epic's proposed story 5. S-1030 may keep this step in a shell, as the epic left it open; if so, this draft is dropped.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/hostapi/design.go`, `design_test.go`, `contract_test.go` | Criterion 1. Layout: `design.go` holds the design reads and their spec list. D-0612 for `contract_test.go`. |
| `flaiover/src/routes/design/+page.svelte`, `design.svelte.test.ts` | Criterion 2. S-1038 changes the same page; a trial merge judges it. |
| `docs/users/flai-reference.md`, `docs/users/flaiover.md` | Criterion 4. |

Not taken: `docs/users/flai.md` (38%), `design/system/flaiover-dashboard.md` (36%), and `design/system/flai-cli.md` (33%). Their co-change comes through the host API files every method changes. No folder touch.

`after`:

- S-1031: this story reads its run record, which follows a method with no status of its own.
- S-1032: this story reads its `Actions.svelte` and `/api/actions` route, for the design page's button.

Figures:

- Forecast 45m, raised from `flai forecast`'s 24m. The method writes and commits files on main, which needs its refusal when they exist and a test of the commit.
- Cost of delay: waiting for the epic's input on TH-1580.
