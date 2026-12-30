---
id: S-1106
type: story
nature: improvement
title: The close-out runs TestNoSourceFileIsOver2000Lines only when the branch changes flai/internal/check, so a file grown past 2,000 lines is found only in the validating lane
status: backlog
owner: alex
created: 2026-12-30T15:04:57Z
updated: 2026-12-30T15:04:57Z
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
    time_lost_per_cycle: 25m
    by: flai
    at: 2026-12-30T15:04:57Z
---
# S-1106 The close-out runs TestNoSourceFileIsOver2000Lines only when the branch changes flai/internal/check, so a file grown past 2,000 lines is found only in the validating lane

## Goal

This story remediates [I-0598](../../../design/issues/I-0598-the-close-out-runs-testnosourcefileisover2000lines-only-when-the-branch-changes.md), "The close-out runs TestNoSourceFileIsOver2000Lines only when the branch changes flai/internal/check, so a file grown past 2,000 lines is found only in the validating lane". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0598 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0598 is closed with `flai issue close I-0598 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0598. time_lost_per_cycle 25m: 25m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T10:18:16Z, 0.2 days before this story; under one cycle counts as one).
