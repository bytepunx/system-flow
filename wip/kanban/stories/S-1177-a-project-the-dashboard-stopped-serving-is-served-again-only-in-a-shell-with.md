---
id: S-1177
type: story
nature: improvement
title: A project the dashboard stopped serving is served again only in a shell, with flai serve project add
status: backlog
owner: alex
created: 2027-01-02T08:59:38Z
updated: 2027-01-02T08:59:38Z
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
    at: 2027-01-02T08:59:38Z
---
# S-1177 A project the dashboard stopped serving is served again only in a shell, with flai serve project add

## Goal

This story remediates [I-0552](../../../design/issues/I-0552-a-project-the-dashboard-stopped-serving-is-served-again-only-in-a-shell-with.md), "A project the dashboard stopped serving is served again only in a shell, with flai serve project add". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0552 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0552 is closed with `flai issue close I-0552 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0552. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1.1 cycles of 168h (first reported 2026-12-25T08:17:23Z, 8 days before this story).
