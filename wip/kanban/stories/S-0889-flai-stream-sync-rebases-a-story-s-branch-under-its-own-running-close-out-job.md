---
id: S-0889
type: story
nature: remediation
title: flai stream sync rebases a story's branch under its own running close-out job, so the job runs its tiers over a tree that changes beneath it
status: backlog
owner: alex
created: 2026-12-08T08:46:49Z
updated: 2026-12-08T08:46:49Z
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
    time_lost_per_cycle: 19m
    by: flai
    at: 2026-12-08T08:46:49Z
---
# S-0889 flai stream sync rebases a story's branch under its own running close-out job, so the job runs its tiers over a tree that changes beneath it

## Goal

This story remediates [I-0424](../../../design/issues/I-0424-flai-stream-sync-rebases-a-story-s-branch-under-its-own-running-close-out-job.md), "flai stream sync rebases a story's branch under its own running close-out job, so the job runs its tiers over a tree that changes beneath it". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0424 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0424 is closed with `flai issue close I-0424 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0424. time_lost_per_cycle 19m: 25m per occurrence × 1 occurrence ÷ 1.3 cycles of 168h (first reported 2026-11-29T00:07:39Z, 9.4 days before this story).
