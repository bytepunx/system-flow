---
id: S-0880
type: story
nature: improvement
title: Notifications should show the project name and take user to the correct tab
status: in-progress
owner: alex
created: 2026-12-07T23:15:13Z
updated: 2026-12-07T23:20:48Z
transitions:
  - to: ready
    at: 2026-12-07T23:15:14Z
    by: alex
  - to: in-progress
    at: 2026-12-07T23:15:35Z
    by: agent-S-0880
tags: []
touches: [flaiover/src, design/system/flaiover-dashboard.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 303
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-07
      work: 35
  models:
    - model: claude-opus-5-5
      input: 74
      output: 442
      cache_read: 6862161
      cache_write: 229070
      cost: 2.7734
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: alex
    at: 2026-12-07T23:15:13Z
---
# S-0880 Notifications should show the project name and take user to the correct tab

## Goal

When flaiover pops up a notification, it should include the project's full name and clicking the notification should take the operator to the proper page/tab.

## Acceptance criteria
- [x] Notifications contain the project's full name (either in the header or in place of the URL)
- [x] Clicking a notification should take the operator to the appropriate page/tab

## Tasks
- T-3735 Desktop notifications name the project and open the entry's page in its tab on a click

## Notes
