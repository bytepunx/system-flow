---
id: S-1108
type: story
nature: remediation
title: TestRoundTripRepositoryItems validates items against the baseline workflow, so the first story accepted through the validating lane fails every close-out's integration tier
status: backlog
owner: alex
created: 2026-12-30T15:05:08Z
updated: 2026-12-30T15:05:08Z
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
    time_lost_per_cycle: 13m
    by: flai
    at: 2026-12-30T15:05:08Z
---
# S-1108 TestRoundTripRepositoryItems validates items against the baseline workflow, so the first story accepted through the validating lane fails every close-out's integration tier

## Goal

This story remediates [I-0504](../../../design/issues/I-0504-testroundtriprepositoryitems-validates-items-against-the-baseline-workflow-so.md), "TestRoundTripRepositoryItems validates items against the baseline workflow, so the first story accepted through the validating lane fails every close-out's integration tier". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0504 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0504 is closed with `flai issue close I-0504 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0504. time_lost_per_cycle 13m: 20m per occurrence × 1 occurrence ÷ 1.5 cycles of 168h (first reported 2026-12-19T22:40:18Z, 10.7 days before this story).
