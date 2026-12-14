---
id: S-0962
type: story
nature: improvement
title: "A planner's cost of delay question on a story already in progress holds the finished story's acceptance: S-0940 waited 42,269 s in review for a figure that ordered nothing by then"
status: backlog
owner: alex
created: 2026-12-14T20:13:59Z
updated: 2026-12-14T20:13:59Z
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
      seconds: 97
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 6
          output: 5231
          cache_read: 623054
          cache_write: 28285
          cost: 0.7865
        - model: claude-haiku-5-5
          input: 33
          output: 12547
          cache_read: 2158055
          cache_write: 43062
          cost: 0.1387
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 11h44m
    by: flai
    at: 2026-12-14T20:13:59Z
---
# S-0962 A planner's cost of delay question on a story already in progress holds the finished story's acceptance: S-0940 waited 42,269 s in review for a figure that ordered nothing by then

## Goal

This story remediates [I-0475](../../../design/issues/I-0475-a-planner-s-cost-of-delay-question-on-a-story-already-in-progress-holds-the.md), "A planner's cost of delay question on a story already in progress holds the finished story's acceptance: S-0940 waited 42,269 s in review for a figure that ordered nothing by then", which the analysis in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0475 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0475 is closed with `flai issue close I-0475 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0475: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0475. time_lost_per_cycle 11h44m carried over from I-0475's Impact section. Its Impact time_lost_per_cycle was taken rather than the 11h44m derived from its cost and count.

Strategic usage carried over from I-0475: analyzer 1m37s, 0.9252 USD.
