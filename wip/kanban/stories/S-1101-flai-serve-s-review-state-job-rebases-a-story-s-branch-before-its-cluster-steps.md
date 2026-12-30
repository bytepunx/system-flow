---
id: S-1101
type: story
nature: improvement
title: flai serve's review state job rebases a story's branch before its cluster steps, and kluster.AtHead counts no deploy whose commit the rebase took out of the head's history, so a main commit that changes only wip/ redeploys the namespace in place
status: backlog
owner: alex
created: 2026-12-30T12:33:07Z
updated: 2026-12-30T12:33:07Z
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
    time_lost_per_cycle: 33m
    by: flai
    at: 2026-12-30T12:33:07Z
---
# S-1101 flai serve's review state job rebases a story's branch before its cluster steps, and kluster.AtHead counts no deploy whose commit the rebase took out of the head's history, so a main commit that changes only wip/ redeploys the namespace in place

## Goal

This story remediates [I-0528](../../../design/issues/I-0528-flai-serve-s-review-state-job-rebases-a-story-s-branch-before-its-cluster-steps.md), "flai serve's review state job rebases a story's branch before its cluster steps, and kluster.AtHead counts no deploy whose commit the rebase took out of the head's history, so a main commit that changes only wip/ redeploys the namespace in place". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0528 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0528 is closed with `flai issue close I-0528 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0528. time_lost_per_cycle 33m: 33m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-24T06:06:25Z, 6.3 days before this story; under one cycle counts as one).
