---
id: S-1102
type: story
nature: remediation
title: A story kept in review on a rebase's stop can still reach a send-back or a stall in three edge cases ADR-0401 leaves open
status: backlog
owner: alex
created: 2026-12-30T12:33:08Z
updated: 2026-12-30T12:33:08Z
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
    time_lost_per_cycle: 30m
    by: flai
    at: 2026-12-30T12:33:08Z
---
# S-1102 A story kept in review on a rebase's stop can still reach a send-back or a stall in three edge cases ADR-0401 leaves open

## Goal

This story remediates [I-0520](../../../design/issues/I-0520-a-story-kept-in-review-on-a-rebase-s-stop-can-still-reach-a-send-back-or-a.md), "A story kept in review on a rebase's stop can still reach a send-back or a stall in three edge cases ADR-0401 leaves open". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0520 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0520 is closed with `flai issue close I-0520 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0520. time_lost_per_cycle 30m: 30m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-23T07:11:09Z, 7.2 days before this story).
