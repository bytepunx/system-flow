---
id: S-1193
type: story
nature: remediation
title: flai guard passes xargs flai with no command, so a role or a sub-agent runs any flai command from xargs's input
status: backlog
owner: alex
created: 2027-01-02T08:59:59Z
updated: 2027-01-02T08:59:59Z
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
    time_lost_per_cycle: 5m
    by: flai
    at: 2027-01-02T08:59:59Z
---
# S-1193 flai guard passes xargs flai with no command, so a role or a sub-agent runs any flai command from xargs's input

## Goal

This story remediates [I-0627](../../../design/issues/I-0627-flai-guard-passes-xargs-flai-with-no-command-so-a-role-or-a-sub-agent-runs-any.md), "flai guard passes xargs flai with no command, so a role or a sub-agent runs any flai command from xargs's input". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0627 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0627 is closed with `flai issue close I-0627 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0627. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2027-01-01T03:01:19Z, 1.2 days before this story; under one cycle counts as one).
