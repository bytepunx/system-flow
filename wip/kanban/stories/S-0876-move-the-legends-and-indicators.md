---
id: S-0876
type: story
nature: improvement
title: Move the legends and indicators
status: backlog
owner: alex
created: 2026-12-06T07:38:34Z
updated: 2026-12-06T07:38:34Z
transitions: []
tags: [dashboard]
touches: [flaiover/src]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    penalty_per_week: 20
    by: alex
    at: 2026-12-06T07:38:34Z
---
# S-0876 Move the legends and indicators

## Goal

For the different legends (nature, type, agents) on the board page change each from a horizontal list to a vertical stack with a thin frame and the title at the top. Place these, the epic filter, and the Agent activity panel inside a collapsing container with an appropriate heading next to the arrow toggle.

## Acceptance criteria
- [ ] The legends/controls and agent activity panel are all contained within a collapsible pane
- [ ] The collapsed/expanded state persists between page refresh/redraw/navigation events like the toggle choices and epic filter
- [ ] The nature, type, and agents control sets are all in containers that stack each item vertically and that align with one another horizontally

## Tasks

## Notes
