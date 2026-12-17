---
id: S-0988
type: story
nature: improvement
title: A planner's touches for a removal story miss the callers of what it removes
status: backlog
owner: alex
created: 2026-12-17T08:26:30Z
updated: 2026-12-17T08:26:30Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 40m
    by: flai
    at: 2026-12-17T08:26:30Z
---
# S-0988 A planner's touches for a removal story miss the callers of what it removes

## Goal

This story remediates [I-0469](../../../design/issues/I-0469-a-planner-s-touches-for-a-removal-story-miss-the-callers-of-what-it-removes.md), "A planner's touches for a removal story miss the callers of what it removes". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0469 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0469 is closed with `flai issue close I-0469 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0469. time_lost_per_cycle 40m: 40m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-12T04:24:33Z, 5.2 days before this story; under one cycle counts as one).
