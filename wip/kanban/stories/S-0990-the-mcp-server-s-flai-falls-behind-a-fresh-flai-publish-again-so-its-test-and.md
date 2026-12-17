---
id: S-0990
type: story
nature: improvement
title: The MCP server's flai falls behind a fresh flai publish again, so its test and task_done tools refuse the story's manifest
status: backlog
owner: alex
created: 2026-12-17T08:26:33Z
updated: 2026-12-17T08:26:33Z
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
          input: 34
          output: 12547
          cache_read: 2158055
          cache_write: 43062
          cost: 0.1387
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-17T08:26:33Z
---
# S-0990 The MCP server's flai falls behind a fresh flai publish again, so its test and task_done tools refuse the story's manifest

## Goal

This story remediates [I-0471](../../../design/issues/I-0471-the-mcp-server-s-flai-falls-behind-a-fresh-flai-publish-again-so-its-test-and.md), "The MCP server's flai falls behind a fresh flai publish again, so its test and task_done tools refuse the story's manifest", which the analysis in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0471 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0471 is closed with `flai issue close I-0471 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0471: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0471. time_lost_per_cycle 10m carried over from I-0471's Impact section. Its Impact time_lost_per_cycle was taken rather than the 20m derived from its cost and count.

Strategic usage carried over from I-0471: analyzer 1m38s, 0.9252 USD.
