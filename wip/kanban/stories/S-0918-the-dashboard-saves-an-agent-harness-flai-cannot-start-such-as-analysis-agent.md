---
id: S-0918
type: story
nature: remediation
title: The dashboard saves an agent harness flai cannot start, such as analysis.agent harness meclod, and the run that needs it fails only when it starts
status: backlog
owner: alex
created: 2026-12-09T00:06:29Z
updated: 2026-12-09T00:06:29Z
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
      seconds: 106
      estimated: true
      models:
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
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 62h
    by: flai
    at: 2026-12-09T00:06:29Z
---
# S-0918 The dashboard saves an agent harness flai cannot start, such as analysis.agent harness meclod, and the run that needs it fails only when it starts

## Goal

This story remediates [I-0440](../../../design/issues/I-0440-the-dashboard-saves-an-agent-harness-flai-cannot-start-such-as-analysis-agent.md), "The dashboard saves an agent harness flai cannot start, such as analysis.agent harness meclod, and the run that needs it fails only when it starts", which the analysis in [2026-12-02-all.md](../../../design/analysis/2026-12-02-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0440 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0440 is closed with `flai issue close I-0440 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0440: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0440. time_lost_per_cycle 62h carried over from I-0440's Impact section.

Strategic usage carried over from I-0440: analyzer 1m46s, 1.1930 USD.
