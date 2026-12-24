---
id: S-1059
type: story
nature: remediation
title: The operators guide's shell list names E-0043 stories with 'Gap until S-nnnn', a forward reference the documentation convention bans
status: backlog
parent: E-0043
owner: alex
created: 2026-12-24T04:21:24Z
updated: 2026-12-24T04:21:24Z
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
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-24T04:21:24Z
---
# S-1059 The operators guide's shell list names E-0043 stories with 'Gap until S-nnnn', a forward reference the documentation convention bans

## Goal

This story remediates [I-0525](../../../design/issues/I-0525-the-operators-guide-s-shell-list-names-e-0043-stories-with-gap-until-s-nnnn-a.md), "The operators guide's shell list names E-0043 stories with 'Gap until S-nnnn', a forward reference the documentation convention bans". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0525 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0525 is closed with `flai issue close I-0525 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0525. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-24T04:21:17Z, 0 days before this story; under one cycle counts as one).
