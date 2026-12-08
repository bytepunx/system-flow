---
id: S-0892
type: story
nature: remediation
title: "Design sentences the code contradicts: ci.md's race detector on macOS, markdown.md's yaml in flaiover, metrics.md's WIP series and unnamed keys, flai-cli.md's missing dashboard logs row, the analyzer's MultiEdit"
status: done
owner: alex
created: 2026-12-08T08:46:51Z
updated: 2026-12-08T11:07:35Z
transitions:
  - to: ready
    at: 2026-12-08T09:08:33Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-08T10:22:20Z
    by: agent-S-0892
  - to: review
    at: 2026-12-08T11:06:18Z
    by: agent-S-0892
  - to: done
    at: 2026-12-08T11:07:35Z
    by: orchestrator
tags: [docs, flai]
topics: [documentation, metrics]
touches: [CLAUDE.md, design/conventions/tooling.md, design/tech/ci.md, design/tech/markdown.md, design/tech/sveltekit.md, design/system/strategic-agents.md, design/system/project-manifest.md, design/system/flai-cli.md, design/system/metrics.md, design/adrs/README.md, flai/cmd/design_doc_test.go, design/issues/I-0390-design-sentences-the-code-contradicts-ci-md-s-race-detector-on-macos-markdown.md, design/adrs/0343-metrics-md-defines-wip-as-the-one-count-flai-stats-reports-and-names-the-stats.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2454
  priced_by: harness
  turns:
    - day: 2026-12-08
      work: 97
  models:
    - model: claude-opus-5-5
      input: 486
      output: 87877
      cache_read: 35742359
      cache_write: 721520
      cost: 13.472
  strategic:
    - kind: planner
      seconds: 183
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 41
          output: 19700
          cache_read: 2842859
          cache_write: 130708
          cost: 2.0084
    - kind: orchestrator
      seconds: 136
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 36
          output: 390
          cache_read: 1377406
          cache_write: 154394
          cost: 0.5099
        - model: claude-sonnet-5-5
          input: 6
          output: 48
          cache_read: 35611
          cache_write: 29598
          cost: 0.0544
    - kind: analyzer
      seconds: 418
      estimated: true
      models:
        - model: claude-fable-5-1
          input: 102
          output: 12117
          cache_read: 740537
          cache_write: 63820
          cost: 2.0683
        - model: claude-fable-5-2
          input: 31
          output: 19348
          cache_read: 2905734
          cache_write: 104788
          cost: 3.0319
        - model: claude-haiku-5-5
          input: 106
          output: 44389
          cache_read: 6252407
          cache_write: 160078
          cost: 0.3939
        - model: claude-opus-5-5
          input: 29
          output: 4665
          cache_read: 1264948
          cache_write: 28114
          cost: 0.487
cost_of_delay:
  inputs:
    time_lost_per_cycle: 19m
    by: flai
    at: 2026-12-08T08:46:51Z
  value: 47.5
  by: planner-S-0892
  at: 2026-12-08T09:04:33Z
forecast:
  duration: 1h
  delivery: 2026-12-08T11:11:00Z
  basis: "Its own forecast of 1h; 1st in the pull order with an in-progress limit of 3, behind S-0888, S-0889 and S-0890."
  by: flai
  at: 2026-12-08T09:57:51Z
finalized:
  by: orchestrator
  at: 2026-12-08T09:07:39Z
---
# S-0892 Design sentences the code contradicts: ci.md's race detector on macOS, markdown.md's yaml in flaiover, metrics.md's WIP series and unnamed keys, flai-cli.md's missing dashboard logs row, the analyzer's MultiEdit

## Goal

This story remediates [I-0390](../../../design/issues/I-0390-design-sentences-the-code-contradicts-ci-md-s-race-detector-on-macos-markdown.md), "Design sentences the code contradicts: ci.md's race detector on macOS, markdown.md's yaml in flaiover, metrics.md's WIP series and unnamed keys, flai-cli.md's missing dashboard logs row, the analyzer's MultiEdit", which the analyses in [2026-11-16-all.md](../../../design/analysis/2026-11-16-all.md), [2026-11-27-all.md](../../../design/analysis/2026-11-27-all.md), [2026-12-02-all.md](../../../design/analysis/2026-12-02-all.md) and [2026-12-07-all.md](../../../design/analysis/2026-12-07-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0390 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0390 is closed with `flai issue close I-0390 --reason` saying what fixed it

## Tasks
- T-3784 Bring design/tech's CI, markdown, and SvelteKit pages in step with the workflow and flaiover's lockfile
- T-3785 Say in CLAUDE.md and tooling.md's project additions that the flaiover dashboard is built and run by flai dashboard
- T-3786 Make the analyzer's and the curator's guard rows in strategic-agents.md name MultiEdit and ADR-0141's shell refusal
- T-3787 Correct project-manifest.md's pull-request sentence and document dashboard.bind
- T-3788 Add flai-cli.md's missing configuration keys, stored entries, command rows, and the subprojects MCP tools
- T-3789 Record in an ADR and in metrics.md that WIP is one count and name the stats report's top-level keys
- T-3790 Test that flai-cli.md names every MCP tool the server registers and metrics.md every top-level key of the stats report
- T-3791 Close I-0390 saying which sentences were corrected and which test now guards them

## Notes

The analyzer found I-0390: the analyses the goal links give its evidence.

Cost of delay inputs set by flai from I-0390. time_lost_per_cycle 19m: 15m per occurrence × 4 occurrences ÷ 3.2 cycles of 168h (first reported 2026-11-16T06:16:30Z, 22.1 days before this story).

Strategic usage carried over from I-0390: analyzer 6m58s, 5.9811 USD.

### Planning

Proposed solution: correct each sentence that still stands at HEAD in the document that holds it, record the metrics.md change in an ADR as CLAUDE.md asks of that contract, and add one Go test that fails when an MCP tool the server registers is missing from `design/system/flai-cli.md` or a top-level key of the `flai stats --json` report is missing from `design/system/metrics.md`. Those two are the instances the code can check against itself. The version and workflow sentences in `design/tech/` get no test: a version test would fail every dependency bump made without the doc in hand, and `documentation.md` already asks for the bump.

What stands at HEAD, as the explorer read it on 2026-12-08:

| Instance | File | State |
|----------|------|-------|
| "Not started; see E-0003" | `CLAUDE.md` | standing |
| "The dashboard does not exist yet (E-0003)" | `design/conventions/tooling.md` | standing |
| Race detector on Linux and macOS | `design/tech/ci.md` | standing |
| `yaml` 2.9 in flaiover | `design/tech/markdown.md` | standing |
| kit 2.63, svelte 5.56, playwright 1.60, prettier 3.8 | `design/tech/sveltekit.md` | standing |
| Analyzer's guard row lacks `MultiEdit`; "Other shell commands pass, as a sub-agent's do (ADR-0060)" against ADR-0141 | `design/system/strategic-agents.md` | standing (analyzer and curator rows) |
| "Nothing acts on pull-request yet"; no `dashboard.bind` | `design/system/project-manifest.md` | standing; `checks` is documented now |
| `dashboard.no_restart`, stored `components` and `mcp`, `serve components max-servers`, `kluster deployments --with-limit`, `formula run --ready` row, MCP `subprojects` and `subproject_edit` | `design/system/flai-cli.md` | standing; `flai dashboard logs` is fixed |
| WIP as a series; no `window_days`, `throughput`, `burnup`, `cfd`, `aging` key | `design/system/metrics.md` | standing; `summary` and `groups` are named |

Left out: ADR-0101's Consequences sentence, which the 2026-12-02 instance names, because an accepted ADR is immutable and I-0440 records that defect.

Touches, and where each came from:

- `CLAUDE.md`, `design/conventions/tooling.md`, `design/tech/ci.md`, `design/tech/markdown.md`, `design/tech/sveltekit.md`, `design/system/strategic-agents.md`, `design/system/project-manifest.md`, `design/system/flai-cli.md`, `design/system/metrics.md`: design, the files I-0390's instances name, each confirmed standing at HEAD.
- `design/adrs/README.md`: design, the ADR index the metrics ADR regenerates; the ADR's own file is new, and `flai task done` adds it to the touches.
- `flai/cmd/design_doc_test.go`: layout, a new test file beside `flai/cmd/settings_doc_test.go`, whose helpers it reuses.
- `design/issues/I-0390-design-sentences-the-code-contradicts-ci-md-s-race-detector-on-macos-markdown.md`: declared by the second criterion, closed with `flai issue close`.
- Co-change left out: `flai touches suggest` ranks `docs/users/flai.md` (48%) and `docs/operators/settings.md` (12%) first, but no command's behaviour changes, and `settings.md` already indexes `dashboard.no_restart`, `dashboard.bind`, and `checks`.

No folder touch, and no `after`: the story reads nothing another open story writes.

Forecast: `flai forecast` gave 29m from 122 s per unit over 97 done large-band remediation stories, times size 14. Raised to 1h: eight tasks, one a new ADR and one a new Go test that must find the MCP tool registry and the stats report's keys, which the median doc-fix story does not carry. Delivery moved by the same 31 minutes, to 2026-12-08T11:08:00Z.

Cost of delay: `flai cod` gave 47.50 USD a week from flai's input, 19m lost per 168h cycle at 150 USD an hour. It stands: every agent reads the CLAUDE.md and `tooling.md` sentences each session, but the input is the operator's, set from the issue's count.

### Accepted by the orchestrator

- Verified: 3ed91b5e556c7b9883148a6a9dbdbee72e1ebf6d
- At: 2026-12-08T11:07:35Z

Verdict: pass at 3ed91b5e556c7b9883148a6a9dbdbee72e1ebf6d
- 1: CLAUDE.md, design/conventions/tooling.md, design/tech/ci.md, design/tech/markdown.md, design/tech/sveltekit.md, design/system/strategic-agents.md, design/system/project-manifest.md, design/system/flai-cli.md, design/system/metrics.md, design/adrs/0343-metrics-md-defines-wip-as-the-one-count-flai-stats-reports-and-names-the-stats.md, design/adrs/README.md, flai/cmd/design_doc_test.go
- 2: design/issues/I-0390-design-sentences-the-code-contradicts-ci-md-s-race-detector-on-macos-markdown.md, design/issues/summary.md
