---
id: S-0992
type: story
nature: remediation
title: flaiover/e2e/board-layout.e2e.ts fails because its faked board answer has no lanes or transitions, which the board has read since S-0753
status: backlog
owner: alex
created: 2026-12-17T08:26:35Z
updated: 2026-12-17T08:26:35Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: flai
    at: 2026-12-17T08:26:35Z
---
# S-0992 flaiover/e2e/board-layout.e2e.ts fails because its faked board answer has no lanes or transitions, which the board has read since S-0753

## Goal

This story remediates [I-0480](../../../design/issues/I-0480-flaiover-e2e-board-layout-e2e-ts-fails-because-its-faked-board-answer-has-no.md), "flaiover/e2e/board-layout.e2e.ts fails because its faked board answer has no lanes or transitions, which the board has read since S-0753". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0480 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0480 is closed with `flai issue close I-0480 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0480. time_lost_per_cycle 15m: 15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-16T05:39:35Z, 1.1 days before this story; under one cycle counts as one).
