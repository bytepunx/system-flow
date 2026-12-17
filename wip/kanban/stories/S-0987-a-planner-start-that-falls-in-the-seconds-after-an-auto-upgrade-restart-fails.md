---
id: S-0987
type: story
nature: remediation
title: A planner start that falls in the seconds after an auto-upgrade restart fails because the project's HTTP MCP server is not up yet, and is not tried again for an hour or more
status: backlog
owner: alex
created: 2026-12-17T08:26:29Z
updated: 2026-12-17T08:26:29Z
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
    time_lost_per_cycle: 1h
    by: flai
    at: 2026-12-17T08:26:29Z
---
# S-0987 A planner start that falls in the seconds after an auto-upgrade restart fails because the project's HTTP MCP server is not up yet, and is not tried again for an hour or more

## Goal

This story remediates [I-0476](../../../design/issues/I-0476-a-planner-start-that-falls-in-the-seconds-after-an-auto-upgrade-restart-fails.md), "A planner start that falls in the seconds after an auto-upgrade restart fails because the project's HTTP MCP server is not up yet, and is not tried again for an hour or more", which the analysis in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0476 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0476 is closed with `flai issue close I-0476 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0476: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0476. time_lost_per_cycle 1h carried over from I-0476's Impact section. Its Impact time_lost_per_cycle was taken rather than the 1h derived from its cost and count.

Strategic usage carried over from I-0476: analyzer 1m37s, 0.9252 USD.
