---
id: S-0966
type: story
nature: remediation
title: Agents Run panes are not paged
status: backlog
owner: alex
created: 2026-12-14T20:31:52Z
updated: 2026-12-14T20:31:52Z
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
    penalty_per_week: 0
    by: alex
    at: 2026-12-14T20:31:52Z
---
# S-0966 Agents Run panes are not paged

## Goal

All Agent pages have a `Runs` pane that does not have paging implemented causing uncontrolled vertical scrolling.

## Acceptance criteria
- [ ] All Agent's `Runs` panes have paging with a default page size of 25.

## Tasks

## Notes
