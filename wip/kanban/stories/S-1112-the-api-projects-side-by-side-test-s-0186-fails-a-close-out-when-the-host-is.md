---
id: S-1112
type: story
nature: improvement
title: The /api/projects side-by-side test (S-0186) fails a close-out when the host is loaded, seeing no concurrent calls
status: backlog
owner: alex
created: 2026-12-30T15:05:32Z
updated: 2026-12-30T15:05:32Z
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
    time_lost_per_cycle: 20m
    by: flai
    at: 2026-12-30T15:05:32Z
---
# S-1112 The /api/projects side-by-side test (S-0186) fails a close-out when the host is loaded, seeing no concurrent calls

## Goal

This story remediates [I-0600](../../../design/issues/I-0600-the-api-projects-side-by-side-test-s-0186-fails-a-close-out-when-the-host-is.md), "The /api/projects side-by-side test (S-0186) fails a close-out when the host is loaded, seeing no concurrent calls". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0600 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0600 is closed with `flai issue close I-0600 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0600. time_lost_per_cycle 20m: 20m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T11:38:58Z, 0.1 days before this story; under one cycle counts as one).
