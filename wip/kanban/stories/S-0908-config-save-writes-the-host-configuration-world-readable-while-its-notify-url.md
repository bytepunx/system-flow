---
id: S-0908
type: story
nature: improvement
title: config.Save writes the host configuration world-readable while its notify URL may carry a secret
status: backlog
owner: alex
created: 2026-12-09T00:06:18Z
updated: 2026-12-09T00:06:18Z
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
      seconds: 85
      estimated: true
      models:
        - model: claude-fable-5-1
          input: 55
          output: 5532
          cache_read: 391176
          cache_write: 29513
          cost: 0.9652
        - model: claude-opus-5-5
          input: 29
          output: 4664
          cache_read: 1264948
          cache_write: 28114
          cost: 0.487
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 3m
    by: flai
    at: 2026-12-09T00:06:18Z
---
# S-0908 config.Save writes the host configuration world-readable while its notify URL may carry a secret

## Goal

This story remediates [I-0417](../../../design/issues/I-0417-config-save-writes-the-host-configuration-world-readable-while-its-notify-url.md), "config.Save writes the host configuration world-readable while its notify URL may carry a secret", which the analysis in [2026-11-27-all.md](../../../design/analysis/2026-11-27-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0417 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0417 is closed with `flai issue close I-0417 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0417: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0417. time_lost_per_cycle 3m: 5m per occurrence × 1 occurrence ÷ 1.6 cycles of 168h (first reported 2026-11-27T22:47:02Z, 11.1 days before this story).

Strategic usage carried over from I-0417: analyzer 1m25s, 1.4522 USD.
