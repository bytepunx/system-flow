---
id: S-1060
type: story
nature: remediation
title: design/system/flai-cli.md describes flai/internal/actions, run.status, and the run notification as if they exist
status: backlog
parent: E-0043
owner: alex
created: 2026-12-24T04:21:25Z
updated: 2026-12-24T04:21:25Z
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
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-24T04:21:25Z
---
# S-1060 design/system/flai-cli.md describes flai/internal/actions, run.status, and the run notification as if they exist

## Goal

This story remediates [I-0526](../../../design/issues/I-0526-design-system-flai-cli-md-describes-flai-internal-actions-run-status-and-the.md), "design/system/flai-cli.md describes flai/internal/actions, run.status, and the run notification as if they exist". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0526 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0526 is closed with `flai issue close I-0526 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0526. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-24T04:21:20Z, 0 days before this story; under one cycle counts as one).
