---
id: S-1103
type: story
nature: remediation
title: flai's markdown lint reads a root .markdownlint-cli2.yaml with no config key in place of .markdownlint.yaml, and follows no extends, so it lints wip/ with markdownlint's default rules
status: in-progress
owner: alex
created: 2026-12-30T15:04:39Z
updated: 2026-12-30T16:15:47Z
transitions:
  - to: ready
    at: 2026-12-30T15:11:55Z
    by: alex
  - to: in-progress
    at: 2026-12-30T16:04:59Z
    by: agent-S-1103
tags: [cli]
topics: [markdown, lint]
touches: [flai/internal/mdlint/config.go, flai/internal/mdlint/mdlint_test.go, flai/internal/mdlint/kept_test.go, flai/internal/check/check_test.go, docs/users/flai.md, design/system/flai-cli.md, design/issues/I-0603-flai-s-markdown-lint-reads-a-root-markdownlint-cli2-yaml-with-no-config-key-in.md, design/issues/summary.md, design/issues/I-0615-flai-s-markdown-lint-passes-over-enabled-false-in-a-rule-s-options-so-it.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 372
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-30
      test_runs: 7
      work: 10
  models:
    - model: claude-opus-5-6
      input: 36
      output: 370
      cache_read: 3835340
      cache_write: 309748
      cost: 3.3202
  strategic:
    - kind: planner
      seconds: 273
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 30
          output: 24226
          cache_read: 3050908
          cache_write: 285415
          cost: 3.3781
    - kind: orchestrator
      seconds: 252
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 22
          output: 148
          cache_read: 1083421
          cache_write: 122672
          cost: 1.5359
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: flai
    at: 2026-12-30T15:04:39Z
  value: 75
  by: planner-S-1103
  at: 2026-12-30T15:09:57Z
forecast:
  duration: 45m
  delivery: 2026-12-30T17:05:00Z
  basis: "Its own forecast of 45m; 2nd in the pull order with an in-progress limit of 2, behind S-1054, S-1091 and S-1092."
  by: flai
  at: 2026-12-30T15:13:12Z
finalized:
  by: alex
  at: 2026-12-30T15:11:46Z
---
# S-1103 flai's markdown lint reads a root .markdownlint-cli2.yaml with no config key in place of .markdownlint.yaml, and follows no extends, so it lints wip/ with markdownlint's default rules

## Goal

This story remediates [I-0603](../../../design/issues/I-0603-flai-s-markdown-lint-reads-a-root-markdownlint-cli2-yaml-with-no-config-key-in.md), "flai's markdown lint reads a root .markdownlint-cli2.yaml with no config key in place of .markdownlint.yaml, and follows no extends, so it lints wip/ with markdownlint's default rules". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0603 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0603 is closed with `flai issue close I-0603 --reason` saying what fixed it

## Tasks
- T-4759 flai's markdown lint reads its rules from the file markdownlint-cli2 reads them from, and follows extends
- T-4760 The user guide and the CLI design say which markdownlint file flai reads its rules from
- T-4761 I-0603 is closed with what fixed it

## Notes

Cost of delay inputs set by flai from I-0603. time_lost_per_cycle 30m: 30m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T13:49:21Z, 0.1 days before this story; under one cycle counts as one).

### Planning

Planned by planner-S-1103 on 2026-12-30. The plan is summarised on TH-1783, which asks the operator to confirm the solution.

The cause, read in the code. `Load` in `flai/internal/mdlint/config.go` takes the first file in `ConfigFiles`, where the cli2 files come before the `.markdownlint.*` files, and `Parse` skips `extends`.

The proposed solution: read the rules from the file markdownlint-cli2 reads them from, and follow `extends`. The pinned markdownlint-cli2 0.24.2, run on scratch projects, let `.markdownlint.yaml` win even over a cli2 file with a `config` key. I-0603's proposal keeps the cli2 file's `config` first, so this goes further. No ADR: ADR-0061 already makes markdownlint-cli2 the authority.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `flai/internal/mdlint/config.go` | Goal: `Load`, `Parse`, and `ConfigFiles`. |
| `flai/internal/mdlint/mdlint_test.go` | Goal: `TestConfig`, which expects the wrong order, and the test that reproduces I-0603. |
| `flai/internal/mdlint/kept_test.go` | Layout: the tests of the configuration's hash, which must cover an extended file. |
| `flai/internal/check/check_test.go` | Layout: the test of `markdown.config`, which a missing extended file gives. |
| `docs/users/flai.md` | Design: § Check the repository lists the configuration files. |
| `design/system/flai-cli.md` | Design: says what the configuration's hash is taken over. |
| I-0603's file and `design/issues/summary.md` | Criterion 2. |

Left out, with why:

- `expected.txt`, `blockquote.md`, `doc.go`, `inline.go`, `mdlint.go`, and `rules.go` under `flai/internal/mdlint/`, co-change 17% to 83%: they change with what a rule reports, and no rule changes.
- `flai/internal/check/check_records.go`, `flai/internal/check/items.go`, and `flai/internal/hostapi/docs.go`: they call `Load` and take its answer or its error as it is.

Forecast 45m, raised from flai's 29m. S-0836, a recent fix in the same package, took 48m of agent time. Delivery is flai's, plus the 16m added.

Cost of delay 75 USD a week: flai's figure, unchanged. I-0603 counts one occurrence.

No `after`: the story reads no other open story's output.
