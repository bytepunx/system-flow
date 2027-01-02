---
id: S-1155
type: story
nature: improvement
title: Issues a story was made from stay uncommitted in the main checkout, so issue_close from the story's worktree cannot find them
status: backlog
owner: alex
created: 2027-01-02T08:59:13Z
updated: 2027-01-02T08:59:13Z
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
    time_lost_per_cycle: 6m
    by: flai
    at: 2027-01-02T08:59:13Z
---
# S-1155 Issues a story was made from stay uncommitted in the main checkout, so issue_close from the story's worktree cannot find them

## Goal

This story remediates [I-0511](../../../design/issues/I-0511-issues-a-story-was-made-from-stay-uncommitted-in-the-main-checkout-so-issue.md), "Issues a story was made from stay uncommitted in the main checkout, so issue_close from the story's worktree cannot find them". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0511 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0511 is closed with `flai issue close I-0511 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0511. time_lost_per_cycle 6m: 5m per occurrence × 2 occurrences ÷ 1.8 cycles of 168h (first reported 2026-12-20T22:45:29Z, 12.4 days before this story).
