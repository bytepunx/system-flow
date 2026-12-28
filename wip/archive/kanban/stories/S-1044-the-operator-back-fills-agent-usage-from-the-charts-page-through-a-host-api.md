---
id: S-1044
type: story
nature: improvement
title: The operator back-fills agent usage from the charts page, through a host API method, in place of flai serve agent usage --all --write
status: done
parent: E-0043
owner: alex
created: 2026-12-23T04:01:22Z
updated: 2026-12-25T06:02:27Z
transitions:
  - to: ready
    at: 2026-12-24T22:33:53Z
    by: alex
  - to: in-progress
    at: 2026-12-24T23:51:54Z
    by: agent-S-1044
  - to: review
    at: 2026-12-25T00:53:16Z
    by: agent-S-1044
  - to: validate
    at: 2026-12-25T05:59:51Z
    by: flai
  - to: done
    at: 2026-12-25T06:02:27Z
    by: alex
tags: [cli, dashboard]
topics: [dashboard, planning]
touches: [flai/internal/hostapi/usage.go, flai/internal/hostapi/usage_test.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts, "flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts", flai/cmd/serve_usage.go, docs/users/flai-reference.md, docs/users/flaiover.md, docs/operators/index.md, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/users/flai.md, flai/cmd/serve_usage_test.go]
after: [S-1031, S-1032]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3693
  priced_by: harness
  turns:
    - day: 2026-12-24
      work: 21
    - day: 2026-12-25
      ceremony: 2
      work: 54
  subagents:
    - type: general-purpose
      runs: 3
      calls: 94
      cost: 3.5521
      last: 2026-12-25T00:24:15Z
  models:
    - model: claude-opus-5-5
      input: 2097
      output: 75305
      cache_read: 23799156
      cache_write: 886704
      cost: 11.9226
  strategic:
    - kind: planner
      seconds: 137
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 40
          output: 12743
          cache_read: 1382422
          cache_write: 73114
          cost: 1.1164
    - kind: orchestrator
      seconds: 68
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 17
          output: 99
          cache_read: 579598
          cache_write: 78780
          cost: 0.2472
        - model: claude-opus-5-6
          input: 1
          output: 5
          cache_read: 39387
          cache_write: 11969
          cost: 0.0461
forecast:
  duration: 1h
  delivery: 2026-12-25T01:40:00Z
  basis: "Its own forecast of 1h; 4th in the pull order with an in-progress limit of 4, behind S-1014, S-1036, S-1039, S-1041, S-0241, S-1042 and S-1043."
  by: flai
  at: 2026-12-24T22:49:07Z
finalized:
  by: alex
  at: 2026-12-23T04:25:38Z
---
# S-1044 The operator back-fills agent usage from the charts page, through a host API method, in place of flai serve agent usage --all --write

## Goal

When a chart lacks the usage of past stories, the charts page tells the operator to run `flai serve agent usage --all --write` on the host. A host API method runs it (`serve.Measure` in `flai/internal/serve/usage.go`), and the page draws **Measure usage**. The run has no status of its own, so the button follows it through the run record S-1031 adds, and the chart reloads when the run ends.

## Acceptance criteria

- [x] A host API write method, such as `usage.measure`, back-fills agent usage for every story as `flai serve agent usage --all --write` does (`flai/cmd/serve_usage.go`). It is registered with the host action S-1030 decides, refused while it is off, and runs detached, since it can take minutes.
- [x] The charts page (`routes/charts/[kind]`) draws **Measure usage** with S-1032's `Actions.svelte` where it named the command. The button follows the run through the run record, and the chart reloads once it passes.
- [x] Tests cover the method, refused and run, and the page's button through to the reload.
- [x] `docs/users/flai-reference.md` lists the method, and `docs/users/flaiover.md` the button.

## Tasks
- T-4443 A host API method back-fills agent usage for every story, detached, behind the host action S-1030 names
- T-4444 The charts page draws Measure usage, follows the run, and reloads the chart once it passes
- T-4445 The flai reference lists the usage method and the dashboard guide its button

## Notes

One of the epic's proposed story 5.

### Planning

Touches, where each came from:

| Touch | Task | Source |
|-------|------|--------|
| `flai/internal/hostapi/usage.go` (new), `usage_test.go` (new), `writes_methods.go`, `contract_test.go` | T-4443 | Declared. Criterion 1. Layout: `writeMethods` merges each file's specs with `maps.Copy`; `detachTimeout` lets a run outlive its request, as `checks.run` in `writes_host.go` does. |
| `flai/internal/hostapi/writes_test.go` | T-4443 | Co-change, 5%, and layout: its table of every write method and its check of each detached spec (about line 3706) cover a new method. |
| `flaiover/src/lib/server/agent.ts` | T-4443 | Co-change, 4%, and layout: the contract test in `contract_test.go` fails unless `REQUIRED_METHODS` lists the method, with the flai release that brings it. |
| `flaiover/src/routes/charts/[kind]/+page.svelte`, `charts.svelte.test.ts` | T-4444 | Declared. Criterion 2; the command is at line 344, and `load()` reloads the chart. S-1038 changes the same page; a trial merge judges it. |
| `flai/cmd/serve_usage.go` | T-4445 | Layout: `docs/users/flai-reference.md` is generated from command help (`scripts/flai-reference.sh`), so the method is named in `flai serve agent usage`'s help, as `analyze.run` is in `flai analyze`'s. |
| `docs/users/flai-reference.md`, `docs/users/flaiover.md` | T-4445 | Declared. Criterion 4. |
| `docs/operators/index.md` | T-4445 | Co-change, 16%, and layout: its agents section says `flai serve agent usage --all --write` measures every story; it gains the button. |
| `design/system/flaiover-dashboard.md` | T-4445 | Co-change, 35%, and design: S-1030's inventory row C35 is this page's command, and its place names the method once it exists. |

Not taken: `docs/users/flai.md` (37%), `design/system/flai-cli.md` (33%), and `docs/operators/settings.md` (27%). Their co-change comes through `writes_methods.go` and the reference script; the method adds no flag and no flai guide section. No folder touch.

`after`:

- S-1031: this story reads its run record (`run.status` and the `run` event, ADR-0402 as S-1030 drafts it), which follows a method with no status of its own.
- S-1032: this story reads its `Actions.svelte` and `/api/actions` route, for the charts page's button.

Figures:

- Forecast 1h, raised from `flai forecast`'s 34m (size 17: 4 criteria, 13 touches). A detached run followed through the run record, a chart reloaded after it with a test that drives the run to its end, and a reference regenerated from command help are more than the size counts. Delivery moved by the same 26m.
- Cost of delay: no value. `flai cod` refuses: neither S-1044 nor E-0043 has inputs. TH-1580 asks the operator for `time_lost_per_cycle: 3h` on E-0043; the value is worked out once that is set.
- 2026-12-25T05:59:51Z: moved to validate: approved by alex at 2026-12-25T05:57:43Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
