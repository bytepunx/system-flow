---
id: S-0969
type: story
nature: remediation
title: Stories should not reach review with unaccepted criteria
status: backlog
owner: alex
created: 2026-12-15T19:17:25Z
updated: 2026-12-15T19:17:25Z
transitions: []
tags: [dashboard, cli]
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
    at: 2026-12-15T19:17:25Z
---
# S-0969 Stories should not reach review with unaccepted criteria

## Goal

Stories keep making it to review with unchecked acceptance criteria. The story agent must explicitly ask the operator before doing this rather than the it or any other agent sending the story to review with unaccepted criteria.

## Acceptance criteria
- [ ] Stories never reach review with unchecked acceptance criteria without an explicit approval from the operator.

## Tasks

## Notes
