---
id: S-1094
type: story
nature: improvement
title: A story blocked on a date keeps its in-progress lane until the date comes, so S-1014 holds one of two lanes for 16 days
status: backlog
owner: alex
created: 2026-12-30T12:32:58Z
updated: 2026-12-30T12:32:58Z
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
          output: 5799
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
    time_lost_per_cycle: 1h48m
    by: flai
    at: 2026-12-30T12:32:58Z
---
# S-1094 A story blocked on a date keeps its in-progress lane until the date comes, so S-1014 holds one of two lanes for 16 days

## Goal

This story remediates [I-0512](../../../design/issues/I-0512-a-story-blocked-on-a-date-keeps-its-in-progress-lane-until-the-date-comes-so-s.md), "A story blocked on a date keeps its in-progress lane until the date comes, so S-1014 holds one of two lanes for 16 days", which the analysis in [2026-12-21-all.md](../../../design/analysis/2026-12-21-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0512 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0512 is closed with `flai issue close I-0512 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0512: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0512. time_lost_per_cycle 1h48m carried over from I-0512's Impact section. Its Impact time_lost_per_cycle was taken rather than the 1h23m derived from its cost and count.

Strategic usage carried over from I-0512: analyzer 1m3s, 0.8742 USD.
