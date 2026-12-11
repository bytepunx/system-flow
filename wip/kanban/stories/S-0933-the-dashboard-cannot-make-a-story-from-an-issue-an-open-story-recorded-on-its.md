---
id: S-0933
type: story
nature: improvement
title: The dashboard cannot make a story from an issue an open story recorded on its branch, because flai issue story --story leaves its Remediation edit uncommitted in that story's worktree
status: backlog
owner: alex
created: 2026-12-11T04:44:23Z
updated: 2026-12-11T04:46:43Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-11T04:44:23Z
finalized:
  by: alex
  at: 2026-12-11T04:46:43Z
---
# S-0933 The dashboard cannot make a story from an issue an open story recorded on its branch, because flai issue story --story leaves its Remediation edit uncommitted in that story's worktree

## Goal

This story remediates [I-0456](../../../design/issues/I-0456-the-dashboard-cannot-make-a-story-from-an-issue-an-open-story-recorded-on-its.md), "The dashboard cannot make a story from an issue an open story recorded on its branch, because flai issue story --story leaves its Remediation edit uncommitted in that story's worktree". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0456 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0456 is closed with `flai issue close I-0456 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0456. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-09T03:48:52Z, 2 days before this story; under one cycle counts as one).
