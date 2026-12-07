---
id: S-0879
type: story
nature: improvement
title: Allow operators to create stories from issues in the Issues view
status: backlog
owner: alex
created: 2026-12-07T23:08:33Z
updated: 2026-12-07T23:08:33Z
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
    time_lost_per_cycle: 2h
    by: alex
    at: 2026-12-07T23:08:33Z
---
# S-0879 Allow operators to create stories from issues in the Issues view

## Goal

The issues view under Documentation does not currently provide any means for an operator to have stories created to address the issues.

Add the same style interface to the Issues page that already exists in the Review page for a story - allow the operator to select issues to generate stories for and a "Create Story for Selected Issues" button that is only enabled if one or more issues are checked. Please also add a select all/select none style toggle.

## Acceptance criteria
- [ ] an operator can select the issues they want to create stories for in the Issues page
- [ ] an operator can select all the issues or deselect all issues
- [ ] an operator can create stories for selected issues so long as at least one issue is selected for story creation

## Tasks

## Notes
