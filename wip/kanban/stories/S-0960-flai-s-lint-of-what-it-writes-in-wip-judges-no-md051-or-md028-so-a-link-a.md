---
id: S-0960
type: story
nature: remediation
title: flai's lint of what it writes in wip judges no MD051 or MD028, so a link a planner wrote in a task and the orchestrator quoted in its activity log refused four acceptances until the operator fixed the lines
status: backlog
owner: alex
created: 2026-12-14T20:13:57Z
updated: 2026-12-14T20:13:57Z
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
          input: 7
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
    time_lost_per_cycle: 4h
    by: flai
    at: 2026-12-14T20:13:57Z
---
# S-0960 flai's lint of what it writes in wip judges no MD051 or MD028, so a link a planner wrote in a task and the orchestrator quoted in its activity log refused four acceptances until the operator fixed the lines

## Goal

This story remediates [I-0473](../../../design/issues/I-0473-flai-s-lint-of-what-it-writes-in-wip-judges-no-md051-or-md028-so-a-link-a.md), "flai's lint of what it writes in wip judges no MD051 or MD028, so a link a planner wrote in a task and the orchestrator quoted in its activity log refused four acceptances until the operator fixed the lines", which the analysis in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0473 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0473 is closed with `flai issue close I-0473 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0473: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0473. time_lost_per_cycle 4h carried over from I-0473's Impact section. Its Impact time_lost_per_cycle was taken rather than the 4h derived from its cost and count.

Strategic usage carried over from I-0473: analyzer 1m38s, 0.9252 USD.
