---
id: S-1188
type: story
nature: remediation
title: flai guard refuses a verifier git range-diff, which delegation.md and the verifier's definition tell it to run when it reviews a fix
status: backlog
owner: alex
created: 2027-01-02T08:59:50Z
updated: 2027-01-02T08:59:50Z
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
    at: 2027-01-02T08:59:50Z
---
# S-1188 flai guard refuses a verifier git range-diff, which delegation.md and the verifier's definition tell it to run when it reviews a fix

## Goal

This story remediates [I-0609](../../../design/issues/I-0609-flai-guard-refuses-a-verifier-git-range-diff-which-delegation-md-and-the.md), "flai guard refuses a verifier git range-diff, which delegation.md and the verifier's definition tell it to run when it reviews a fix". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0609 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0609 is closed with `flai issue close I-0609 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0609. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T14:14:59Z, 2.8 days before this story; under one cycle counts as one).
