---
id: S-1147
type: story
nature: remediation
title: The close-out commits edits made while its tiers ran and records its pass at that commit
status: backlog
owner: alex
created: 2027-01-02T08:59:05Z
updated: 2027-01-02T08:59:05Z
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
    at: 2027-01-02T08:59:05Z
---
# S-1147 The close-out commits edits made while its tiers ran and records its pass at that commit

## Goal

This story remediates [I-0519](../../../design/issues/I-0519-the-close-out-commits-edits-made-while-its-tiers-ran-and-records-its-pass-at.md), "The close-out commits edits made while its tiers ran and records its pass at that commit". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0519 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0519 is closed with `flai issue close I-0519 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0519. time_lost_per_cycle 10m: 15m per occurrence × 1 occurrence ÷ 1.5 cycles of 168h (first reported 2026-12-22T17:16:13Z, 10.7 days before this story).
