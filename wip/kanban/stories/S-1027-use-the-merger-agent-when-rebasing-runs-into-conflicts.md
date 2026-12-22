---
id: S-1027
type: story
nature: improvement
title: Use the merger agent when rebasing runs into conflicts
status: backlog
owner: alex
created: 2026-12-22T12:35:08Z
updated: 2026-12-22T12:35:08Z
transitions: []
tags: [cli, dashboard]
touches: [flaiover/src, flai/cmd]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h
    by: alex
    at: 2026-12-22T12:35:08Z
---
# S-1027 Use the merger agent when rebasing runs into conflicts

## Goal

Stories should not move to review when the rebase fails due to merge conflicts.

Instead, if a rebase fails with conflicts, use the merger agent and UX to handle them before moving the story to review.

## Acceptance criteria
- [ ] Stories do not land in the review lane if they did not rebase onto main successfully
- [ ] Use the merger agent and merge UX to resolve conflicts on rebase

## Tasks

## Notes
