---
id: S-1164
type: story
nature: remediation
title: permission_prompt takes the dashboard's own Resolved. entry as the owner's refusal, though the owner replies allow after it, since the first entry after the ask is the answer
status: backlog
owner: alex
created: 2027-01-02T08:59:23Z
updated: 2027-01-02T08:59:23Z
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
    time_lost_per_cycle: 10m
    by: flai
    at: 2027-01-02T08:59:23Z
---
# S-1164 permission_prompt takes the dashboard's own Resolved. entry as the owner's refusal, though the owner replies allow after it, since the first entry after the ask is the answer

## Goal

This story remediates [I-0597](../../../design/issues/I-0597-permission-prompt-takes-the-dashboard-s-own-resolved-entry-as-the-owner-s.md), "permission_prompt takes the dashboard's own Resolved. entry as the owner's refusal, though the owner replies allow after it, since the first entry after the ask is the answer". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0597 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0597 is closed with `flai issue close I-0597 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0597. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T09:39:02Z, 3 days before this story; under one cycle counts as one).
