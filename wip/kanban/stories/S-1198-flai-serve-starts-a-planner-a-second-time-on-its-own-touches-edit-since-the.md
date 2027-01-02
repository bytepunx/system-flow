---
id: S-1198
type: story
nature: improvement
title: flai serve starts a planner a second time on its own touches edit, since the planner's shell writes as system-flow
status: backlog
owner: alex
created: 2027-01-02T09:00:07Z
updated: 2027-01-02T09:00:07Z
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
    time_lost_per_cycle: 1m
    by: flai
    at: 2027-01-02T09:00:07Z
---
# S-1198 flai serve starts a planner a second time on its own touches edit, since the planner's shell writes as system-flow

## Goal

This story remediates [I-0623](../../../design/issues/I-0623-flai-serve-starts-a-planner-a-second-time-on-its-own-touches-edit-since-the.md), "flai serve starts a planner a second time on its own touches edit, since the planner's shell writes as system-flow". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0623 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0623 is closed with `flai issue close I-0623 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0623. time_lost_per_cycle 1m: 1m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-31T14:25:48Z, 1.8 days before this story; under one cycle counts as one).
