---
id: S-1189
type: story
nature: remediation
title: Confirming a recommendation on a thread confirms the newest one at that moment, not the one the operator saw, so one posted meanwhile is confirmed unread
status: backlog
owner: alex
created: 2027-01-02T08:59:52Z
updated: 2027-01-02T08:59:52Z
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
    time_lost_per_cycle: 5m
    by: flai
    at: 2027-01-02T08:59:52Z
---
# S-1189 Confirming a recommendation on a thread confirms the newest one at that moment, not the one the operator saw, so one posted meanwhile is confirmed unread

## Goal

This story remediates [I-0617](../../../design/issues/I-0617-confirming-a-recommendation-on-a-thread-confirms-the-newest-one-at-that-moment.md), "Confirming a recommendation on a thread confirms the newest one at that moment, not the one the operator saw, so one posted meanwhile is confirmed unread". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0617 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0617 is closed with `flai issue close I-0617 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0617. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-31T06:46:22Z, 2.1 days before this story; under one cycle counts as one).
