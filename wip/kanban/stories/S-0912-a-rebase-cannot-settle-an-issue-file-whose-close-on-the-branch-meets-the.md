---
id: S-0912
type: story
nature: improvement
title: A rebase cannot settle an issue file whose close on the branch meets the remediates line main wrote when it made the story, so the story's first sync after the close stops
status: backlog
owner: alex
created: 2026-12-09T00:06:21Z
updated: 2026-12-09T00:06:21Z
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
    at: 2026-12-09T00:06:21Z
---
# S-0912 A rebase cannot settle an issue file whose close on the branch meets the remediates line main wrote when it made the story, so the story's first sync after the close stops

## Goal

This story remediates [I-0433](../../../design/issues/I-0433-a-rebase-cannot-settle-an-issue-file-whose-close-on-the-branch-meets-the.md), "A rebase cannot settle an issue file whose close on the branch meets the remediates line main wrote when it made the story, so the story's first sync after the close stops". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0433 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0433 is closed with `flai issue close I-0433 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0433. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.4 cycles of 168h (first reported 2026-11-29T08:27:35Z, 9.7 days before this story).
