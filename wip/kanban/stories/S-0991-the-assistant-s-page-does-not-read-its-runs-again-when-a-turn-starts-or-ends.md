---
id: S-0991
type: story
nature: remediation
title: The assistant's page does not read its runs again when a turn starts or ends, since flai serve's agent event for a turn reaches the dashboard with no story and is dropped
status: backlog
owner: alex
created: 2026-12-17T08:26:34Z
updated: 2026-12-17T08:26:34Z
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
    time_lost_per_cycle: 20m
    by: flai
    at: 2026-12-17T08:26:34Z
---
# S-0991 The assistant's page does not read its runs again when a turn starts or ends, since flai serve's agent event for a turn reaches the dashboard with no story and is dropped

## Goal

This story remediates [I-0472](../../../design/issues/I-0472-the-assistant-s-page-does-not-read-its-runs-again-when-a-turn-starts-or-ends.md), "The assistant's page does not read its runs again when a turn starts or ends, since flai serve's agent event for a turn reaches the dashboard with no story and is dropped", which the analysis in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0472 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0472 is closed with `flai issue close I-0472 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0472: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0472. time_lost_per_cycle 20m: 10m per occurrence × 2 occurrences ÷ 1 cycle of 168h (first reported 2026-12-13T02:01:25Z, 4.3 days before this story; under one cycle counts as one).

Strategic usage carried over from I-0472: analyzer 1m38s, 0.9252 USD.
