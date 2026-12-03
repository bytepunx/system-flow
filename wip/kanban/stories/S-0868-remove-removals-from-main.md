---
id: S-0868
type: story
nature: improvement
title: "Remove \"removals from main\""
status: backlog
owner: alex
created: 2026-12-03T22:40:17Z
updated: 2026-12-03T22:40:17Z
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
    time_lost_per_cycle: 5m
    by: alex
    at: 2026-12-03T22:40:17Z
---
# S-0868 Remove "removals from main"

## Goal

The removals from main often confuses changes to a document (they're usually expansions of existing lines) as "removing changes from main". Remove this behavior as it's only providing false positives.

## Acceptance criteria
- [ ] Remove this check
- [ ] Accept changes to contents in main when the branch is later
- [ ] Rebase on main

## Tasks

## Notes
