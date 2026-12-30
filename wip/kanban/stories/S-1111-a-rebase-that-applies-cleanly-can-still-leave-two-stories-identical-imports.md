---
id: S-1111
type: story
nature: improvement
title: A rebase that applies cleanly can still leave two stories' identical imports duplicated, which only the close-out's svelte-check finds
status: backlog
owner: alex
created: 2026-12-30T15:05:26Z
updated: 2026-12-30T15:05:26Z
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
    at: 2026-12-30T15:05:26Z
---
# S-1111 A rebase that applies cleanly can still leave two stories' identical imports duplicated, which only the close-out's svelte-check finds

## Goal

This story remediates [I-0599](../../../design/issues/I-0599-a-rebase-that-applies-cleanly-can-still-leave-two-stories-identical-imports.md), "A rebase that applies cleanly can still leave two stories' identical imports duplicated, which only the close-out's svelte-check finds". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0599 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0599 is closed with `flai issue close I-0599 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0599. time_lost_per_cycle 20m: 20m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T11:22:07Z, 0.2 days before this story; under one cycle counts as one).
