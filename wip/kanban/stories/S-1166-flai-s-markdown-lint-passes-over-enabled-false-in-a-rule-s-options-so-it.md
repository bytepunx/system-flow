---
id: S-1166
type: story
nature: remediation
title: "flai's markdown lint passes over enabled: false in a rule's options, so it applies a rule markdownlint turns off"
status: backlog
owner: alex
created: 2027-01-02T08:59:26Z
updated: 2027-01-02T12:08:20Z
transitions: []
tags: [cli]
topics: [markdown, lint]
touches: [flai/internal/mdlint/config.go, flai/internal/mdlint/mdlint_test.go, docs/users/flai.md, design/system/flai-cli.md, design/issues/I-0615-flai-s-markdown-lint-passes-over-enabled-false-in-a-rule-s-options-so-it.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 101
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 22
          output: 11790
          cache_read: 1939467
          cache_write: 239520
          cost: 2.5399
    - kind: orchestrator
      seconds: 85
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 16
          output: 110
          cache_read: 806756
          cache_write: 113484
          cost: 1.1586
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2027-01-02T08:59:26Z
  value: 25
  by: planner-S-1166
  at: 2027-01-02T11:59:04Z
forecast:
  duration: 32m
  delivery: 2027-01-04T12:03:00Z
  basis: "Its own forecast of 32m; 42nd in the pull order with an in-progress limit of 2, behind S-1148, S-1160, S-1167, S-1159, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157, S-1158, S-1161, S-1162, S-1163, S-1164 and S-1165."
  by: flai
  at: 2027-01-02T12:08:20Z
finalized:
  by: orchestrator
  at: 2027-01-02T12:01:50Z
---
# S-1166 flai's markdown lint passes over enabled: false in a rule's options, so it applies a rule markdownlint turns off

## Goal

This story remediates [I-0615](../../../design/issues/I-0615-flai-s-markdown-lint-passes-over-enabled-false-in-a-rule-s-options-so-it.md), "flai's markdown lint passes over enabled: false in a rule's options, so it applies a rule markdownlint turns off". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0615 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0615 is closed with `flai issue close I-0615 --reason` saying what fixed it

## Tasks
- T-5042 flai's markdown lint turns a rule off when its options say enabled: false, as markdownlint does
- T-5043 I-0615 is closed with what fixed it

## Notes

Cost of delay inputs set by flai from I-0615. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T16:15:47Z, 2.7 days before this story; under one cycle counts as one).

### Planning

Solution: `build` in `flai/internal/mdlint/config.go` reads `enabled` from a rule's options by the test markdownlint 0.42.2 uses in `getEffectiveConfig`. Without the key the rule is on, and a value JavaScript takes as false turns it off. No ADR is needed: ADR-0061 already makes markdownlint the authority on what the lint reports.

Left out, since I-0615 is about a rule turned off:

- `severity: warning` stays unread. markdownlint-cli2 reports such a rule too and only exits 0, while flai treats the finding as any other.
- A rule given as `0` or an empty string in place of an object, and `default: null`, which markdownlint reads as off and flai as on. Nobody has reported either.

Touches. The story declared none. No folder is kept.

- Design, from I-0615 and the code it names: `flai/internal/mdlint/config.go`, which holds `build` and `RulesVersion`, and `flai/internal/mdlint/mdlint_test.go`, which holds the tests of the configuration.
- Co-change with those two in `flai touches suggest`, 13%: `docs/users/flai.md`, which says what flai reads from the configuration.
- Design: `design/system/flai-cli.md`, which says how `mdlint.Load` reads it.
- The issue's file and `design/issues/summary.md`, which closing it changes.
- Left out of what co-change lists, under `flai/internal/mdlint`: `testdata/cases/expected.txt`, `testdata/cases/blockquote.md`, `doc.go`, `inline.go`, `mdlint.go`, and `rules.go`, which change when a rule is added or finds something else, and `kept_test.go`, whose tests stay as they are.

It waits for no other story.

Forecast 32m, flai's figure from the six touches, unadjusted. S-1103, a larger change to the same file, took 35m of agent time.

Cost of delay 25.00 USD a week, the figure `flai cod` gives for the 10m a cycle flai set from the issue, unadjusted. I-0615 says no project is known to have met the defect, so the figure is more likely high than low.
