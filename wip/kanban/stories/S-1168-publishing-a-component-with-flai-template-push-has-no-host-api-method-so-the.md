---
id: S-1168
type: story
nature: improvement
title: Publishing a component with flai template push has no host API method, so the operator types it in a shell
status: backlog
owner: alex
created: 2027-01-02T08:59:28Z
updated: 2027-01-02T08:59:28Z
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
    time_lost_per_cycle: 4m
    by: flai
    at: 2027-01-02T08:59:28Z
---
# S-1168 Publishing a component with flai template push has no host API method, so the operator types it in a shell

## Goal

This story remediates [I-0521](../../../design/issues/I-0521-publishing-a-component-with-flai-template-push-has-no-host-api-method-so-the.md), "Publishing a component with flai template push has no host API method, so the operator types it in a shell". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0521 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0521 is closed with `flai issue close I-0521 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0521. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.4 cycles of 168h (first reported 2026-12-23T20:51:00Z, 9.5 days before this story).
