---
id: S-1159
type: story
nature: remediation
title: A refused Retry on a story's page shows nothing when the agent host action was turned off after the page loaded
status: backlog
owner: alex
created: 2027-01-02T08:59:18Z
updated: 2027-01-02T08:59:18Z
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
    time_lost_per_cycle: 10m
    by: flai
    at: 2027-01-02T08:59:18Z
---
# S-1159 A refused Retry on a story's page shows nothing when the agent host action was turned off after the page loaded

## Goal

This story remediates [I-0582](../../../design/issues/I-0582-a-refused-retry-on-a-story-s-page-shows-nothing-when-the-agent-host-action-was.md), "A refused Retry on a story's page shows nothing when the agent host action was turned off after the page loaded". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0582 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0582 is closed with `flai issue close I-0582 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0582. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-29T23:00:36Z, 3.4 days before this story; under one cycle counts as one).
