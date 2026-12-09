---
id: S-0897
type: story
nature: improvement
title: The HTTP MCP server takes an agent's identity from the X-Flai-Agent header or the client name, so any holder of the project's one token is served as any agent
status: backlog
owner: alex
created: 2026-12-09T00:06:03Z
updated: 2026-12-09T00:06:03Z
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
      seconds: 191
      estimated: true
      models:
        - model: claude-fable-5-1
          input: 55
          output: 5532
          cache_read: 391176
          cache_write: 29513
          cost: 0.9652
        - model: claude-fable-5-2
          input: 8
          output: 7072
          cache_read: 799263
          cache_write: 38597
          cost: 1.0604
        - model: claude-haiku-5-5
          input: 35
          output: 14895
          cache_read: 2105039
          cache_write: 49847
          cost: 0.1326
        - model: claude-opus-5-5
          input: 29
          output: 4664
          cache_read: 1264948
          cache_write: 28114
          cost: 0.487
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 6m
    by: flai
    at: 2026-12-09T00:06:03Z
---
# S-0897 The HTTP MCP server takes an agent's identity from the X-Flai-Agent header or the client name, so any holder of the project's one token is served as any agent

## Goal

This story remediates [I-0416](../../../design/issues/I-0416-the-http-mcp-server-takes-an-agent-s-identity-from-the-x-flai-agent-header-or.md), "The HTTP MCP server takes an agent's identity from the X-Flai-Agent header or the client name, so any holder of the project's one token is served as any agent", which the analyses in [2026-11-27-all.md](../../../design/analysis/2026-11-27-all.md) and [2026-12-02-all.md](../../../design/analysis/2026-12-02-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0416 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0416 is closed with `flai issue close I-0416 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0416: the analyses the goal links give its evidence.

Cost of delay inputs set by flai from I-0416. time_lost_per_cycle 6m: 5m per occurrence × 2 occurrences ÷ 1.6 cycles of 168h (first reported 2026-11-27T22:46:58Z, 11.1 days before this story).

Strategic usage carried over from I-0416: analyzer 3m11s, 2.6452 USD.
