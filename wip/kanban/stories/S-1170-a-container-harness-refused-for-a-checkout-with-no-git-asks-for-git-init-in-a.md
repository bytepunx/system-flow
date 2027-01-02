---
id: S-1170
type: story
nature: improvement
title: A container harness refused for a checkout with no git asks for git init in a shell, with no host API method for it
status: backlog
owner: alex
created: 2027-01-02T08:59:30Z
updated: 2027-01-02T08:59:30Z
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
    at: 2027-01-02T08:59:30Z
---
# S-1170 A container harness refused for a checkout with no git asks for git init in a shell, with no host API method for it

## Goal

This story remediates [I-0523](../../../design/issues/I-0523-a-container-harness-refused-for-a-checkout-with-no-git-asks-for-git-init-in-a.md), "A container harness refused for a checkout with no git asks for git init in a shell, with no host API method for it". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0523 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0523 is closed with `flai issue close I-0523 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0523. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.4 cycles of 168h (first reported 2026-12-23T20:51:05Z, 9.5 days before this story).
