---
id: S-0890
type: story
nature: remediation
title: flai kluster deploy builds and loads the main checkout's kluster.components, not the story branch's, so a story that adds a component cannot deploy it before acceptance
status: backlog
owner: alex
created: 2026-12-08T08:46:50Z
updated: 2026-12-08T08:46:50Z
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
    time_lost_per_cycle: 30m
    by: flai
    at: 2026-12-08T08:46:50Z
---
# S-0890 flai kluster deploy builds and loads the main checkout's kluster.components, not the story branch's, so a story that adds a component cannot deploy it before acceptance

## Goal

This story remediates [I-0447](../../../design/issues/I-0447-flai-kluster-deploy-builds-and-loads-the-main-checkout-s-kluster-components-not.md), "flai kluster deploy builds and loads the main checkout's kluster.components, not the story branch's, so a story that adds a component cannot deploy it before acceptance". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0447 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0447 is closed with `flai issue close I-0447 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0447. time_lost_per_cycle 30m: 30m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-07T22:31:10Z, 0.4 days before this story; under one cycle counts as one).
