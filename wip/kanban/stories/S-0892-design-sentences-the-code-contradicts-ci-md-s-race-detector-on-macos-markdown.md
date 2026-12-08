---
id: S-0892
type: story
nature: remediation
title: "Design sentences the code contradicts: ci.md's race detector on macOS, markdown.md's yaml in flaiover, metrics.md's WIP series and unnamed keys, flai-cli.md's missing dashboard logs row, the analyzer's MultiEdit"
status: backlog
owner: alex
created: 2026-12-08T08:46:51Z
updated: 2026-12-08T08:46:51Z
transitions: []
tags: []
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
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 19m
    by: flai
    at: 2026-12-08T08:46:51Z
---
# S-0892 Design sentences the code contradicts: ci.md's race detector on macOS, markdown.md's yaml in flaiover, metrics.md's WIP series and unnamed keys, flai-cli.md's missing dashboard logs row, the analyzer's MultiEdit

## Goal

This story remediates [I-0390](../../../design/issues/I-0390-design-sentences-the-code-contradicts-ci-md-s-race-detector-on-macos-markdown.md), "Design sentences the code contradicts: ci.md's race detector on macOS, markdown.md's yaml in flaiover, metrics.md's WIP series and unnamed keys, flai-cli.md's missing dashboard logs row, the analyzer's MultiEdit", which the analyses in [2026-11-16-all.md](../../../design/analysis/2026-11-16-all.md), [2026-11-27-all.md](../../../design/analysis/2026-11-27-all.md), [2026-12-02-all.md](../../../design/analysis/2026-12-02-all.md) and [2026-12-07-all.md](../../../design/analysis/2026-12-07-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0390 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0390 is closed with `flai issue close I-0390 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0390: the analyses the goal links give its evidence.

Cost of delay inputs set by flai from I-0390. time_lost_per_cycle 19m: 15m per occurrence × 4 occurrences ÷ 3.2 cycles of 168h (first reported 2026-11-16T06:16:30Z, 22.1 days before this story).

Strategic usage carried over from I-0390: analyzer 6m58s, 5.9811 USD.
