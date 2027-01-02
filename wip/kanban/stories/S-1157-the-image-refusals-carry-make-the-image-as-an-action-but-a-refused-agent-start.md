---
id: S-1157
type: story
nature: improvement
title: The image refusals carry Make the image as an action, but a refused agent start, close-out, or checks run passes the action to no thread, run record, or refusal data, so the dashboard draws no button for it
status: backlog
owner: alex
created: 2027-01-02T08:59:15Z
updated: 2027-01-02T08:59:15Z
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
    time_lost_per_cycle: 8m
    by: flai
    at: 2027-01-02T08:59:15Z
---
# S-1157 The image refusals carry Make the image as an action, but a refused agent start, close-out, or checks run passes the action to no thread, run record, or refusal data, so the dashboard draws no button for it

## Goal

This story remediates [I-0530](../../../design/issues/I-0530-the-image-refusals-carry-make-the-image-as-an-action-but-a-refused-agent-start.md), "The image refusals carry Make the image as an action, but a refused agent start, close-out, or checks run passes the action to no thread, run record, or refusal data, so the dashboard draws no button for it". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0530 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0530 is closed with `flai issue close I-0530 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0530. time_lost_per_cycle 8m: 10m per occurrence × 1 occurrence ÷ 1.3 cycles of 168h (first reported 2026-12-24T06:55:35Z, 9.1 days before this story).
