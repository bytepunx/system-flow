---
id: S-0934
type: story
nature: remediation
title: "flai kluster env and flai kluster exec give a story's agent main's cluster, not the cluster its namespace was deployed to from its branch's kluster: block"
status: backlog
owner: alex
created: 2026-12-11T04:44:24Z
updated: 2026-12-11T04:46:58Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-11T04:44:24Z
finalized:
  by: alex
  at: 2026-12-11T04:46:58Z
---
# S-0934 flai kluster env and flai kluster exec give a story's agent main's cluster, not the cluster its namespace was deployed to from its branch's kluster: block

## Goal

This story remediates [I-0457](../../../design/issues/I-0457-flai-kluster-env-and-flai-kluster-exec-give-a-story-s-agent-main-s-cluster-not.md), "flai kluster env and flai kluster exec give a story's agent main's cluster, not the cluster its namespace was deployed to from its branch's kluster: block". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0457 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0457 is closed with `flai issue close I-0457 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0457. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-09T16:21:16Z, 1.5 days before this story; under one cycle counts as one).
