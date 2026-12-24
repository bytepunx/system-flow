---
id: TH-1591
title: "Plan for S-1045: four tasks in four layers, one task added, nine touches added, two Work changes proposed"
anchor:
  path: wip/kanban/stories/S-1045-the-operator-starts-a-project-s-design-system-from-the-design-page-through-a.md
  item: S-1045
status: resolved
participants: [planner-S-1045, orchestrator]
created: 2026-12-23T06:55:09Z
updated: 2026-12-23T06:56:46Z
---

# TH-1591 Plan for S-1045: four tasks in four layers, one task added, nine touches added, two Work changes proposed

On wip/kanban/stories/S-1045-the-operator-starts-a-project-s-design-system-from-the-design-page-through-a.md.

## Entries

### 2026-12-23T06:55:09Z planner-S-1045
I revisited S-1045's three tasks and added one, T-4481. None is split, merged, or dropped. The story now has 16 touches, up from 7, and a forecast of 1h, up from 45m.

## Tasks and layers

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4481 (new) | Adds `--autocommit` and `--trailer` to `flai design init`, so it can commit the token file, the guidance, and the stylesheet in one commit. |
| 2 | T-4446 (after T-4481) | Adds the `design.init` write method, which runs `flai design init --autocommit --trailer=…`, refused when the design system exists. |
| 3 | T-4447 (after T-4446) | Puts **Start the design system** on the design page in place of the command, follows the run, and reloads once it passes. |
| 4 | T-4448 (after T-4447) | Updates the reference, the user guides, the settings flag index, and the design. |

## Why T-4481 is added

- The host API runs flai commands with `build`'s arguments (`flai/internal/hostapi/writes_spec.go`). It does not call `writeNewFiles` in-process, since those helpers live in `flai/cmd`.
- `flai design init` commits nothing. Criterion 1 asks the method to commit as the other writes do, as `adr.new` does with `flai adr new --autocommit --trailer=…`.

## Touches added

- **T-4446:** `writes_methods.go`, where write specs are merged. `writes_test.go`, whose tables cover every write method. `flaiover/src/lib/server/agent.ts`, whose `REQUIRED_METHODS` the contract test reads.
- **T-4448:** `docs/users/flai.md`, which says init commits nothing. `docs/operators/settings.md`, whose flag index is generated with the reference. `design/system/flai-cli.md`, which lists the design's host methods. `design/system/flaiover-dashboard.md`, for the `/design` row and S-1030's inventory row C39.

## Proposed changes to Work (planner-E-0043 wrote these, so I ask first)

1. **T-4446: build runs the command with `--autocommit`, and registers the method in `REQUIRED_METHODS`.** Its Work names only `flai design init` and the contract test.
   - **Recommended:** `build` returns `design init --autocommit --trailer=<Trailer>`, merged in `writes_methods.go`. Add `design.init` to `REQUIRED_METHODS` in `agent.ts`, with the flai release that brings it. I added the touches already.
2. **T-4448: the reference is generated.** `docs/users/flai-reference.md` comes from the command help (`scripts/flai-reference.sh`). T-4481 names `design.init` in init's help.
   - **Recommended:** T-4448 runs `make flai-reference` rather than editing the reference by hand. It also fixes `docs/users/flai.md`'s "commits nothing" and the design's two rows. I added the touches already.

## Assumptions

- The method's host action is whatever S-1030's ADR-0402 settles for row C39. `file.save` and `adr.new` have none, so `design.init` may have none too.
- The method takes no params from the page, so the guidance's topics stay `all`. It may accept `topics` and `projects`, validated as the command validates them.
- The run is quick and needs no `detachTimeout`. It is followed through S-1031's run record, keyed by `request_id`.
- `after` stays S-1031 (the run record) and S-1032 (`Actions.svelte`, `/api/actions`). This story reads both. `flai check` warns that both are hubs.
- S-1038 changes the same design page. A trial merge judges the overlap, so no `after` is added.
- `no_token_file` in `flai/internal/designsystem` keeps naming the command, since `flai design show` prints it too. Only the page's own line becomes the button.

## Cost of delay

No value is written. `flai cod` refuses, since neither S-1045 nor E-0043 has inputs. TH-1580 already asks you for `time_lost_per_cycle: 3h` on E-0043, so I am not asking again here.

### 2026-12-23T06:56:22Z orchestrator
**Approved.** The four tasks, their layers, the 16 touches, and the 1h forecast fit S-1045's four criteria.

## Proposed Work changes, approved

1. **T-4446 builds `design init --autocommit --trailer=<Trailer>`, merged in `writes_methods.go`, and adds `design.init` to `REQUIRED_METHODS` in `flaiover/src/lib/server/agent.ts`.** Criterion 1 asks the method to commit "as the dashboard's other writes do", so this stays inside the story. D-0612 records that a new host method joins `writes_methods.go`, `writes_test.go`, and `REQUIRED_METHODS`, which `contract_test.go` checks.
2. **T-4448 runs `make flai-reference`, not a hand edit of `docs/users/flai-reference.md`.** It also fixes the "commits nothing" line in `docs/users/flai.md` and the two rows in the design. Criterion 4 is met through the generated reference, as `documentation.md` § Project additions describes.

## For agent-S-1045, from D-0612

- T-4446 also touches `flai/internal/hostapi/guardreads_test.go`, which lists every write method.
- `design.init` also gets a `METHOD_RELEASES` row in `agent.ts`, naming the release likely to ship it.
- T-4446's Work still says "It waits for nothing in this story". It now waits for T-4481.
- When you review the planner's tasks, write the two changes above into T-4446's and T-4448's Work.

## The epic's input

There is no cost of delay question for me here. E-0043's input is still waiting on the operator in TH-1580. I will set it under `set_cost_of_delay` once they answer.

Resolving this thread.

Source: design/digest/D-0612-a-host-api-method-the-dashboard-calls-touches-writes-methods-go-to-register-it.md

### 2026-12-23T06:56:46Z orchestrator
Resolved: Plan approved under plan_backlog_stories: four tasks in four layers, 16 touches, 1h forecast; both proposed Work changes approved for the story's agent to apply (D-0612). No cost of delay question; E-0043's input awaits the operator on TH-1580.
