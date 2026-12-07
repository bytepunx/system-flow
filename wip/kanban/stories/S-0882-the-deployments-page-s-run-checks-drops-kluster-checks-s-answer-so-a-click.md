---
id: S-0882
type: story
nature: remediation
title: The deployments page's Run checks drops kluster.checks's answer, so a click answered with a running job or queuing nothing looks like it did nothing
status: backlog
owner: alex
created: 2026-12-07T23:36:35Z
updated: 2026-12-07T23:36:48Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    time_lost_per_cycle: 20m
    by: flai
    at: 2026-12-07T23:36:35Z
finalized:
  by: alex
  at: 2026-12-07T23:36:48Z
---
# S-0882 The deployments page's Run checks drops kluster.checks's answer, so a click answered with a running job or queuing nothing looks like it did nothing

## Goal

This story remediates [I-0448](../../../design/issues/I-0448-the-deployments-page-s-run-checks-drops-kluster-checks-s-answer-so-a-click.md), "The deployments page's Run checks drops kluster.checks's answer, so a click answered with a running job or queuing nothing looks like it did nothing". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0448 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0448 is closed with `flai issue close I-0448 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0448. time_lost_per_cycle 20m: 20m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-07T23:00:45Z, 0 days before this story; under one cycle counts as one).
