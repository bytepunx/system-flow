---
id: S-1151
type: story
nature: remediation
title: flai accept fails its git worktree remove when a check writes node's component-props cache into the worktree meanwhile, stops after the fast-forward, and the rebase and resolve job then syncs the dead folder against the main checkout and sends the story back
status: backlog
owner: alex
created: 2027-01-02T08:59:09Z
updated: 2027-01-02T08:59:09Z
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
    time_lost_per_cycle: 11m
    by: flai
    at: 2027-01-02T08:59:09Z
---
# S-1151 flai accept fails its git worktree remove when a check writes node's component-props cache into the worktree meanwhile, stops after the fast-forward, and the rebase and resolve job then syncs the dead folder against the main checkout and sends the story back

## Goal

This story remediates [I-0540](../../../design/issues/I-0540-flai-accept-fails-its-git-worktree-remove-when-a-check-writes-node-s-component.md), "flai accept fails its git worktree remove when a check writes node's component-props cache into the worktree meanwhile, stops after the fast-forward, and the rebase and resolve job then syncs the dead folder against the main checkout and sends the story back". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0540 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0540 is closed with `flai issue close I-0540 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0540. time_lost_per_cycle 11m: 13m per occurrence × 1 occurrence ÷ 1.2 cycles of 168h (first reported 2026-12-24T22:16:38Z, 8.4 days before this story).
