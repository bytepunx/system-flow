---
id: S-1184
type: story
nature: remediation
title: flai guard reads the words after a command substitution as a command of their own, so a write or a git command split by one passes
status: backlog
owner: alex
created: 2027-01-02T08:59:46Z
updated: 2027-01-02T08:59:46Z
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
    at: 2027-01-02T08:59:46Z
---
# S-1184 flai guard reads the words after a command substitution as a command of their own, so a write or a git command split by one passes

## Goal

This story remediates [I-0593](../../../design/issues/I-0593-flai-guard-reads-the-words-after-a-command-substitution-as-a-command-of-their.md), "flai guard reads the words after a command substitution as a command of their own, so a write or a git command split by one passes". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0593 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0593 is closed with `flai issue close I-0593 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0593. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T07:41:41Z, 3.1 days before this story; under one cycle counts as one).
