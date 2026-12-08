---
id: S-0888
type: story
nature: improvement
title: A close-out runs its slow tiers again whole each time main moves under it, and a commit of digest entries alone moves it
status: backlog
owner: alex
created: 2026-12-08T08:46:48Z
updated: 2026-12-08T08:46:48Z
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
          cache_read: 2106470
          cache_write: 66189
          cost: 1.9715
        - model: claude-haiku-5-5
          input: 34
          output: 14650
          cache_read: 1748437
          cache_write: 62912
          cost: 0.1056
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h30m
    by: flai
    at: 2026-12-08T08:46:48Z
---
# S-0888 A close-out runs its slow tiers again whole each time main moves under it, and a commit of digest entries alone moves it

## Goal

This story remediates [I-0444](../../../design/issues/I-0444-a-close-out-runs-its-slow-tiers-again-whole-each-time-main-moves-under-it-and-a.md), "A close-out runs its slow tiers again whole each time main moves under it, and a commit of digest entries alone moves it", which the analysis in [2026-12-07-all.md](../../../design/analysis/2026-12-07-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0444 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0444 is closed with `flai issue close I-0444 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0444: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0444. time_lost_per_cycle 1h30m carried over from I-0444's Impact section. Its Impact time_lost_per_cycle was taken rather than the 13m derived from its cost and count.

Strategic usage carried over from I-0444: analyzer 2m6s, 2.0771 USD.
