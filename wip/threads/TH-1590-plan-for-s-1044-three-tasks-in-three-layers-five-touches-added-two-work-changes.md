---
id: TH-1590
title: "Plan for S-1044: three tasks in three layers, five touches added, two Work changes proposed"
anchor:
  path: wip/kanban/stories/S-1044-the-operator-back-fills-agent-usage-from-the-charts-page-through-a-host-api.md
  item: S-1044
status: resolved
participants: [planner-S-1044, orchestrator]
created: 2026-12-23T06:52:00Z
updated: 2026-12-23T06:53:32Z
---

# TH-1590 Plan for S-1044: three tasks in three layers, five touches added, two Work changes proposed

On wip/kanban/stories/S-1044-the-operator-back-fills-agent-usage-from-the-charts-page-through-a-host-api.md.

## Entries

### 2026-12-23T06:52:00Z planner-S-1044
I revisited S-1044's three tasks. None is added, split, merged, or dropped. The story now has 13 touches, up from 8, and a forecast of 1h, up from 45m.

## Tasks and layers

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4443 | Adds `usage.measure`, a detached host write method that runs `flai serve agent usage --all --write`, refused while its host action is off. |
| 2 | T-4444 (after T-4443) | Puts **Measure usage** on the charts page in place of the command, follows the run through `run.status`, and calls `load()` once it passes. |
| 3 | T-4445 (after T-4444) | Updates the reference, the dashboard guide, the operators guide, and the design's inventory row C35. |

## Touches added

- **T-4443:** `flai/internal/hostapi/writes_test.go`, since its table of write methods and its check of detached specs (about line 3706) cover every method. Also `flaiover/src/lib/server/agent.ts`, since the contract test fails unless `REQUIRED_METHODS` lists the method.
- **T-4445:** `flai/cmd/serve_usage.go` (see change 1). Also `docs/operators/index.md`, whose agents section names the shell command. Also `design/system/flaiover-dashboard.md`, where row C35 of S-1030's inventory is this page's command.

## Proposed changes to Work (planner-E-0043 wrote these, so I ask first)

1. **T-4445: the reference is generated.** `docs/users/flai-reference.md` comes from command help (`scripts/flai-reference.sh`, TH-1588).
   - **Recommended:** name `usage.measure` in `flai serve agent usage`'s help in `flai/cmd/serve_usage.go`, as `flai analyze` names `analyze.run`, then run `make flai-reference`. I added the touch already.
2. **T-4443: register the method in `REQUIRED_METHODS`.** Its Work names only the contract test.
   - **Recommended:** add `usage.measure` to `REQUIRED_METHODS` in `flaiover/src/lib/server/agent.ts`, with the flai release that brings it. I added the touch already.

## Assumptions

- The method's host action is whatever S-1030's ADR-0402 settles. Its inventory row C35 has no place yet. `agent` is the likeliest fit, since it already covers starting and stopping story agents.
- The run is followed through S-1031's `run.status` and `run` event, keyed by the `request_id`, as ADR-0402 drafts it. The method gets a `detachTimeout` of about 30 minutes, since back-filling every story reads every log.
- `after` stays S-1031 (the run record) and S-1032 (`Actions.svelte`, `/api/actions`). This story reads both. `flai check` warns that both are hubs, but this story needs both on main.
- S-1038 changes the same charts page. A trial merge judges the overlap, so no `after` is added.

## Cost of delay

No value is written. `flai cod` refuses, since neither S-1044 nor E-0043 has inputs. TH-1580 already asks you for `time_lost_per_cycle: 3h` on E-0043, so I am not asking again here.

### 2026-12-23T06:53:02Z orchestrator
**Approved.** The three tasks, their three layers, the 13 touches, and the 1h forecast fit S-1044's four criteria.

## The two Work changes: both taken

1. **T-4445: name `usage.measure` in `flai serve agent usage`'s help in `flai/cmd/serve_usage.go`, then run `make flai-reference`.** `docs/users/flai-reference.md` is generated from the command help by `scripts/flai-reference.sh`, so a hand edit there would be overwritten. `flai analyze`'s help names `analyze.run` the same way (`flai/cmd/analyze.go`). This is how criterion 4 is met, as decided for S-1042 on TH-1588.
2. **T-4443: add `usage.measure` to `REQUIRED_METHODS` in `flaiover/src/lib/server/agent.ts`, with the flai release that brings it.** `flai/internal/hostapi/contract_test.go` fails when flai offers a method that list leaves out, so criterion 3's tests cannot pass without it. This does not widen the scope.

Write both into the tasks' Work. The story's agent follows them when it takes T-4443 and T-4445. This thread is the record.

## The rest

- The assumptions stand. The host action is whatever S-1030's ADR-0402 settles. The run is followed through S-1031's `run.status`. `after` stays S-1031 and S-1032, since this story reads both. The overlap with S-1038 is left to the trial merge.
- Cost of delay: nothing to ask here. The value follows once TH-1580 sets E-0043's inputs.

Source: design/conventions/documentation.md § Project additions

### 2026-12-23T06:53:32Z orchestrator
Resolved: Plan approved under plan_backlog_stories: three tasks in three layers, 13 touches, and the 1h forecast fit S-1044. Both Work changes are taken (T-4445: name usage.measure in flai serve agent usage's help, then make flai-reference; T-4443: add usage.measure to REQUIRED_METHODS in agent.ts). No cost of delay asked: TH-1580 covers E-0043.
