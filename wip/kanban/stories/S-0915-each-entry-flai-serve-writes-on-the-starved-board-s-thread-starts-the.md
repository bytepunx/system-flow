---
id: S-0915
type: story
nature: improvement
title: Each entry flai serve writes on the starved board's thread starts the orchestrator, which leaves a flai serve notice alone and finds nothing to plan or promote
status: backlog
owner: alex
created: 2026-12-09T00:06:25Z
updated: 2026-12-09T00:06:25Z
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
      seconds: 126
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 21
          output: 12275
          cache_read: 2106469
          cache_write: 66189
          cost: 1.9715
        - model: claude-haiku-5-5
          input: 34
          output: 14650
          cache_read: 1748436
          cache_write: 62912
          cost: 0.1056
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-09T00:06:25Z
---
# S-0915 Each entry flai serve writes on the starved board's thread starts the orchestrator, which leaves a flai serve notice alone and finds nothing to plan or promote

## Goal

This story remediates [I-0445](../../../design/issues/I-0445-each-entry-flai-serve-writes-on-the-starved-board-s-thread-starts-the.md), "Each entry flai serve writes on the starved board's thread starts the orchestrator, which leaves a flai serve notice alone and finds nothing to plan or promote", which the analysis in [2026-12-07-all.md](../../../design/analysis/2026-12-07-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0445 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0445 is closed with `flai issue close I-0445 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0445: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0445. time_lost_per_cycle 10m carried over from I-0445's Impact section. Its Impact time_lost_per_cycle was taken rather than the 1m derived from its cost and count.

Strategic usage carried over from I-0445: analyzer 2m6s, 2.0771 USD.
