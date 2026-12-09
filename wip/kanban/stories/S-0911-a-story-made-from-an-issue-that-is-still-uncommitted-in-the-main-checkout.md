---
id: S-0911
type: story
nature: improvement
title: A story made from an issue that is still uncommitted in the main checkout cannot close it with flai issue close --commit, since its worktree has no copy of the issue file
status: backlog
owner: alex
created: 2026-12-09T00:06:20Z
updated: 2026-12-09T00:06:20Z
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
    time_lost_per_cycle: 4m
    by: flai
    at: 2026-12-09T00:06:20Z
---
# S-0911 A story made from an issue that is still uncommitted in the main checkout cannot close it with flai issue close --commit, since its worktree has no copy of the issue file

## Goal

This story remediates [I-0427](../../../design/issues/I-0427-a-story-made-from-an-issue-that-is-still-uncommitted-in-the-main-checkout.md), "A story made from an issue that is still uncommitted in the main checkout cannot close it with flai issue close --commit, since its worktree has no copy of the issue file". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0427 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0427 is closed with `flai issue close I-0427 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0427. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.4 cycles of 168h (first reported 2026-11-29T07:50:53Z, 9.7 days before this story).
