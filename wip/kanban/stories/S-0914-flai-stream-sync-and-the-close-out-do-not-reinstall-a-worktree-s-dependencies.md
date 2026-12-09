---
id: S-0914
type: story
nature: improvement
title: flai stream sync and the close-out do not reinstall a worktree's dependencies when a synced commit changes a package.json or lockfile, so a story fails another project's tier on a dependency it never touched
status: backlog
owner: alex
created: 2026-12-09T00:06:23Z
updated: 2026-12-09T00:06:23Z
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
    time_lost_per_cycle: 5m
    by: flai
    at: 2026-12-09T00:06:23Z
---
# S-0914 flai stream sync and the close-out do not reinstall a worktree's dependencies when a synced commit changes a package.json or lockfile, so a story fails another project's tier on a dependency it never touched

## Goal

This story remediates [I-0454](../../../design/issues/I-0454-flai-stream-sync-and-the-close-out-do-not-reinstall-a-worktree-s-dependencies.md), "flai stream sync and the close-out do not reinstall a worktree's dependencies when a synced commit changes a package.json or lockfile, so a story fails another project's tier on a dependency it never touched". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0454 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0454 is closed with `flai issue close I-0454 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0454. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-08T23:37:57Z, 0 days before this story; under one cycle counts as one).
