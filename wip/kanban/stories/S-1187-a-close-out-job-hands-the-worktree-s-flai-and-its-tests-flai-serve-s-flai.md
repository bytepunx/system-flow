---
id: S-1187
type: story
nature: remediation
title: A close-out job hands the worktree's flai and its tests flai serve's FLAI_CONFIG, so a branch's tiers run against the operator's configuration
status: backlog
owner: alex
created: 2027-01-02T08:59:49Z
updated: 2027-01-02T08:59:49Z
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
    at: 2027-01-02T08:59:49Z
---
# S-1187 A close-out job hands the worktree's flai and its tests flai serve's FLAI_CONFIG, so a branch's tiers run against the operator's configuration

## Goal

This story remediates [I-0608](../../../design/issues/I-0608-a-close-out-job-hands-the-worktree-s-flai-and-its-tests-flai-serve-s-flai.md), "A close-out job hands the worktree's flai and its tests flai serve's FLAI_CONFIG, so a branch's tiers run against the operator's configuration". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0608 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0608 is closed with `flai issue close I-0608 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0608. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T14:14:38Z, 2.8 days before this story; under one cycle counts as one).
