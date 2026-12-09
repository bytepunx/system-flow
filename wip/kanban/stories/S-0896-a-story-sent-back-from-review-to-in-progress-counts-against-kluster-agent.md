---
id: S-0896
type: story
nature: remediation
title: A story sent back from review to in-progress counts against kluster.agent_namespaces past the in-progress limit, so another story in progress is refused a deploy
status: backlog
owner: alex
created: 2026-12-09T00:06:01Z
updated: 2026-12-09T00:06:01Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: flai
    at: 2026-12-09T00:06:01Z
---
# S-0896 A story sent back from review to in-progress counts against kluster.agent_namespaces past the in-progress limit, so another story in progress is refused a deploy

## Goal

This story remediates [I-0453](../../../design/issues/I-0453-a-story-sent-back-from-review-to-in-progress-counts-against-kluster-agent.md), "A story sent back from review to in-progress counts against kluster.agent_namespaces past the in-progress limit, so another story in progress is refused a deploy". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0453 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0453 is closed with `flai issue close I-0453 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0453. time_lost_per_cycle 15m: 15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-08T23:37:57Z, 0 days before this story; under one cycle counts as one).
