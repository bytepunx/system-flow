---
id: S-1175
type: story
nature: improvement
title: The dashboard's diff view cuts patches for size and sends the operator to git diff in a shell for the rest
status: backlog
owner: alex
created: 2027-01-02T08:59:36Z
updated: 2027-01-02T08:59:36Z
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
    at: 2027-01-02T08:59:36Z
---
# S-1175 The dashboard's diff view cuts patches for size and sends the operator to git diff in a shell for the rest

## Goal

This story remediates [I-0535](../../../design/issues/I-0535-the-dashboard-s-diff-view-cuts-patches-for-size-and-sends-the-operator-to-git.md), "The dashboard's diff view cuts patches for size and sends the operator to git diff in a shell for the rest". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0535 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0535 is closed with `flai issue close I-0535 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0535. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.2 cycles of 168h (first reported 2026-12-24T16:23:38Z, 8.7 days before this story).
