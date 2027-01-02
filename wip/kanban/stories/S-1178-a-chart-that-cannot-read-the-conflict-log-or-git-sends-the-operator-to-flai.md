---
id: S-1178
type: story
nature: improvement
title: A chart that cannot read the conflict log or git sends the operator to flai stats for the reason
status: backlog
owner: alex
created: 2027-01-02T08:59:39Z
updated: 2027-01-02T08:59:39Z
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
    at: 2027-01-02T08:59:39Z
---
# S-1178 A chart that cannot read the conflict log or git sends the operator to flai stats for the reason

## Goal

This story remediates [I-0553](../../../design/issues/I-0553-a-chart-that-cannot-read-the-conflict-log-or-git-sends-the-operator-to-flai.md), "A chart that cannot read the conflict log or git sends the operator to flai stats for the reason". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0553 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0553 is closed with `flai issue close I-0553 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0553. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1.1 cycles of 168h (first reported 2026-12-25T08:17:25Z, 8 days before this story).
