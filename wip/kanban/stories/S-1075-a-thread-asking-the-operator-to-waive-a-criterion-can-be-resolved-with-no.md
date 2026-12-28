---
id: S-1075
type: story
nature: improvement
title: A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held
status: backlog
owner: alex
created: 2026-12-28T23:35:30Z
updated: 2026-12-28T23:35:30Z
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
    at: 2026-12-28T23:35:30Z
---
# S-1075 A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held

## Goal

This story remediates [I-0556](../../../design/issues/I-0556-a-thread-asking-the-operator-to-waive-a-criterion-can-be-resolved-with-no.md), "A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held". The issue recommends this solution:

When the operator resolves a thread that asks for a waiver, flai says whether the story's criteria were waived. If the asking agent named criteria on the thread and none of them is waived, flai asks the operator to waive them or answer otherwise, rather than resolving it silently. A cheaper first step: the thread's resolve offers **Waive criteria n, m** as an action, and the story's agent reads waivers from `item_get` once I-0565 is fixed.

## Acceptance criteria
- [ ] The cause I-0556 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0556 is closed with `flai issue close I-0556 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0556. time_lost_per_cycle 20m: 10m per occurrence × 2 occurrences ÷ 1 cycle of 168h (first reported 2026-12-25T22:47:41Z, 3 days before this story; under one cycle counts as one).
