---
id: S-0967
type: story
nature: improvement
title: "Moved `Committed with acceptance` to its own pane at the end of the review page"
status: ready
owner: alex
created: 2026-12-14T20:40:12Z
updated: 2026-12-14T20:40:13Z
transitions:
  - to: ready
    at: 2026-12-14T20:40:13Z
    by: alex
tags: [dashboard]
touches: [flaiover/src]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    penalty_per_week: 0
    by: alex
    at: 2026-12-14T20:40:12Z
---
# S-0967 Moved `Committed with acceptance` to its own pane at the end of the review page

## Goal

Right now, the Review Page shows a long list of all the changed markdown that is part of how system flow operates. Because these changes occur in the main branch, this can include documentation unrelated to the story.

Projects with a lot of activity can result in very long listings of these changes which are not interesting/helpful to the operator, resulting in a lot of noise and the need to scroll to see the parts that ARE of interest.

Move this list to its own pane to the *bottom* of the Review page with its own side nav so that the top Acceptance pane is focused on relevant/important information that won't force the operator to constantly need to scroll to get to the call to action/status.

## Acceptance criteria
- [ ] `Commited with acceptance` becomes its own pane at the bottom of the review page

## Tasks

## Notes
