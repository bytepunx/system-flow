---
id: S-0939
type: story
nature: remediation
title: flai manifest set drops the comments inside an agent block or a command list it writes again, and flai components config those inside a components block
status: backlog
owner: alex
created: 2026-12-11T04:44:30Z
updated: 2026-12-11T04:47:12Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1m
    by: flai
    at: 2026-12-11T04:44:30Z
finalized:
  by: alex
  at: 2026-12-11T04:47:12Z
---
# S-0939 flai manifest set drops the comments inside an agent block or a command list it writes again, and flai components config those inside a components block

## Goal

This story remediates [I-0465](../../../design/issues/I-0465-flai-manifest-set-drops-the-comments-inside-an-agent-block-or-a-command-list-it.md), "flai manifest set drops the comments inside an agent block or a command list it writes again, and flai components config those inside a components block". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0465 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0465 is closed with `flai issue close I-0465 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0465. time_lost_per_cycle 1m: 1m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-11T03:20:18Z, 0.1 days before this story; under one cycle counts as one).
