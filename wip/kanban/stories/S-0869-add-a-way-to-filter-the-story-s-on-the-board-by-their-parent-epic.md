---
id: S-0869
type: story
nature: improvement
title: Add a way to filter the story's on the board by their parent epic
status: backlog
owner: alex
created: 2026-12-04T18:44:40Z
updated: 2026-12-04T18:44:40Z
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
    penalty_per_week: 50
    by: alex
    at: 2026-12-04T18:44:40Z
---
# S-0869 Add a way to filter the story's on the board by their parent epic

## Goal

The operator may wish to filter the board's stories to show only those belonging to a specific epic.

Add an interface to the board that allows the operator to select an epic as a board filter so that only related stories (and tasks) for that epic are visible.

Also add a context menu option for epic cards that allows the operator to filter to board based on that epic and reflect that change in the board's epic filter control.

## Acceptance criteria
- [ ] An operator can select an epic to filter the board's stories and tasks by (all tasks and stories not belonging to the selected epic are hidden)
- [ ] An operator can right-click an epic card and filter the board for that epic if the filter by card menu is selected
- [ ] Removing the filter should be as simple as choosing "None" from the list of available epics
- [ ] The only epics that should appear as potential filter options should be those that are active and not archived or cancelled

## Tasks

## Notes
