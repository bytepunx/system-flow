---
id: S-0875
type: story
nature: remediation
title: Stories being planned do not show an indicator
status: in-progress
owner: alex
created: 2026-12-06T07:26:07Z
updated: 2026-12-06T07:26:43Z
transitions:
  - to: ready
    at: 2026-12-06T07:26:09Z
    by: alex
  - to: in-progress
    at: 2026-12-06T07:26:17Z
    by: agent-S-0875
tags: [dashboard, cli]
touches: [flaiover/src, flai/cmd]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: alex
    at: 2026-12-06T07:26:07Z
---
# S-0875 Stories being planned do not show an indicator

## Goal

When a story is being planned, it should reflect that with a status icon. This should include stories in the backlog.

## Acceptance criteria
- [ ] When a story or epic is being planned by the planner agent, it should display the assigned svg icon and pulsing dot

## Tasks

## Notes
