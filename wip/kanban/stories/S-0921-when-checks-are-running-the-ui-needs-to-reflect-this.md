---
id: S-0921
type: story
nature: feature
title: When checks are running, the UI needs to reflect this
status: backlog
owner: alex
created: 2026-12-09T17:14:55Z
updated: 2026-12-09T17:14:55Z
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
    time_lost_per_cycle: 30m
    by: alex
    at: 2026-12-09T17:14:55Z
---
# S-0921 When checks are running, the UI needs to reflect this

## Goal

Currently, it is very difficult to know when a check is running, has failed, or is completed.

The deployments and review page need to reflect the current status and when a check is running or has completed, an expandable pane showing the output stream should be visible.

The card needs to add a new icon for both deployments and check scripts to reflect to the user what is taking place.

Use a blue, pulsing dot for both deploy and check. Deploy should use a helm svg (not the branded one with the word helm, just the captain's wheel) and Check should use a checklist svg.

## Acceptance criteria
- [ ] Both deploy and review pages reflect when a check is running, passed, or failed along with a collapsible pane that shows the live output of the checks
- [ ] The card now adequately reflects when a deployment or check activities are occurring.

## Tasks

## Notes
