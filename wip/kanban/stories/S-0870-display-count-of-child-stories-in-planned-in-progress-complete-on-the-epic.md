---
id: S-0870
type: story
nature: improvement
title: Display count of child stories in planned/in-progress/complete on the epic footer
status: backlog
owner: alex
created: 2026-12-05T19:43:30Z
updated: 2026-12-05T19:43:30Z
transitions: []
tags: [dashboard]
touches: [flaiover/src]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
---
# S-0870 Display count of child stories in planned/in-progress/complete on the epic footer

## Goal

At the bottom right of the epic, show the total number of child stories, then the counts of stories that are ready, in progress, and completed (`#: #|#|#`) so that it is easy for an operator to understand where an epic is in terms of its completion.

## Acceptance criteria
- [ ] Epic cards with stories show a set of 3 numbers similar to how the columns work that indicate how many of the epics stories there are total, then how many of each are in ready, in progress, or completed. The first number acts as a total number of stories ready for work while the other three show where each is in terms of the process.

## Tasks

## Notes
