---
id: S-1095
type: story
nature: remediation
title: A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists
status: backlog
owner: alex
created: 2026-12-30T12:32:59Z
updated: 2026-12-30T12:32:59Z
transitions: []
tags: []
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
    - kind: analyzer
      seconds: 63
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 9
          output: 5800
          cache_read: 662491
          cache_write: 27739
          cost: 0.8084
        - model: claude-haiku-5-5
          input: 26
          output: 8302
          cache_read: 1183320
          cache_write: 34193
          cost: 0.0658
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 49m
    by: flai
    at: 2026-12-30T12:32:59Z
---
# S-1095 A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists

## Goal

This story remediates [I-0510](../../../design/issues/I-0510-a-template-upgrade-session-cuts-its-branch-from-the-main-checkout-s-head-not.md), "A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists", which the analysis in [2026-12-21-all.md](../../../design/analysis/2026-12-21-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0510 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0510 is closed with `flai issue close I-0510 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0510: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0510. time_lost_per_cycle 49m: 23m per occurrence × 3 occurrences ÷ 1.4 cycles of 168h (first reported 2026-12-20T22:23:56Z, 9.6 days before this story).

Strategic usage carried over from I-0510: analyzer 1m3s, 0.8742 USD.
