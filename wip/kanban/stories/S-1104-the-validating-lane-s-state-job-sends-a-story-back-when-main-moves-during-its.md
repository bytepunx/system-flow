---
id: S-1104
type: story
nature: remediation
title: The validating lane's state job sends a story back when main moves during its suites on paths the story does not change
status: backlog
owner: alex
created: 2026-12-30T15:04:44Z
updated: 2026-12-30T15:04:44Z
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
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 25m
    by: flai
    at: 2026-12-30T15:04:44Z
---
# S-1104 The validating lane's state job sends a story back when main moves during its suites on paths the story does not change

## Goal

This story remediates [I-0559](../../../design/issues/I-0559-the-validating-lane-s-state-job-sends-a-story-back-when-main-moves-during-its.md), "The validating lane's state job sends a story back when main moves during its suites on paths the story does not change". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0559 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0559 is closed with `flai issue close I-0559 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0559. time_lost_per_cycle 25m: 25m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-28T19:16:30Z, 1.8 days before this story; under one cycle counts as one).
