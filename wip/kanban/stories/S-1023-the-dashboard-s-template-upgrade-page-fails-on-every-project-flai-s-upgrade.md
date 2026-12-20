---
id: S-1023
type: story
nature: remediation
title: "The dashboard's Template upgrade page fails on every project: flai's upgrade host methods refuse the project field the dashboard adds to every call"
status: backlog
owner: alex
created: 2026-12-20T12:13:25Z
updated: 2026-12-20T12:13:37Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: flai
    at: 2026-12-20T12:13:25Z
finalized:
  by: alex
  at: 2026-12-20T12:13:37Z
---
# S-1023 The dashboard's Template upgrade page fails on every project: flai's upgrade host methods refuse the project field the dashboard adds to every call

## Goal

This story remediates [I-0507](../../../design/issues/I-0507-the-dashboard-s-template-upgrade-page-fails-on-every-project-flai-s-upgrade.md), "The dashboard's Template upgrade page fails on every project: flai's upgrade host methods refuse the project field the dashboard adds to every call". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0507 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0507 is closed with `flai issue close I-0507 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0507. time_lost_per_cycle 15m: 15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-20T08:43:10Z, 0.1 days before this story; under one cycle counts as one).
