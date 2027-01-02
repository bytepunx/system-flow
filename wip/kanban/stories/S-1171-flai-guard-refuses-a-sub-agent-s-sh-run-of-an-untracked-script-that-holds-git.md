---
id: S-1171
type: story
nature: improvement
title: flai guard refuses a sub-agent's sh run of an untracked script that holds git commands, read-only ones and git in a temporary folder too, so a task sub-agent cannot run its own new script or its test
status: backlog
owner: alex
created: 2027-01-02T08:59:31Z
updated: 2027-01-02T08:59:31Z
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
    time_lost_per_cycle: 4m
    by: flai
    at: 2027-01-02T08:59:31Z
---
# S-1171 flai guard refuses a sub-agent's sh run of an untracked script that holds git commands, read-only ones and git in a temporary folder too, so a task sub-agent cannot run its own new script or its test

## Goal

This story remediates [I-0529](../../../design/issues/I-0529-flai-guard-refuses-a-sub-agent-s-sh-run-of-an-untracked-script-that-holds-git.md), "flai guard refuses a sub-agent's sh run of an untracked script that holds git commands, read-only ones and git in a temporary folder too, so a task sub-agent cannot run its own new script or its test". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0529 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0529 is closed with `flai issue close I-0529 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0529. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.3 cycles of 168h (first reported 2026-12-24T06:23:45Z, 9.1 days before this story).
