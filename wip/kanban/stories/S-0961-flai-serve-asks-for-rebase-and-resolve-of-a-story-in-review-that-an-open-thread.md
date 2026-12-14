---
id: S-0961
type: story
nature: improvement
title: flai serve asks for rebase and resolve of a story in review that an open thread holds, so S-0940 ran six more close-outs, integration tier and all, while it could not be accepted
status: backlog
owner: alex
created: 2026-12-14T20:13:58Z
updated: 2026-12-14T20:13:58Z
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
      seconds: 98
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
    time_lost_per_cycle: 1h45m
    by: flai
    at: 2026-12-14T20:13:58Z
---
# S-0961 flai serve asks for rebase and resolve of a story in review that an open thread holds, so S-0940 ran six more close-outs, integration tier and all, while it could not be accepted

## Goal

This story remediates [I-0474](../../../design/issues/I-0474-flai-serve-asks-for-rebase-and-resolve-of-a-story-in-review-that-an-open-thread.md), "flai serve asks for rebase and resolve of a story in review that an open thread holds, so S-0940 ran six more close-outs, integration tier and all, while it could not be accepted", which the analysis in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0474 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0474 is closed with `flai issue close I-0474 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0474: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0474. time_lost_per_cycle 1h45m carried over from I-0474's Impact section. Its Impact time_lost_per_cycle was taken rather than the 1h45m derived from its cost and count.

Strategic usage carried over from I-0474: analyzer 1m38s, 0.9252 USD.
