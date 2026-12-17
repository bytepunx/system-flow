---
id: S-0996
type: story
nature: improvement
title: Make better use of horizontal space on the agent page
status: backlog
owner: alex
created: 2026-12-17T20:51:13Z
updated: 2026-12-17T20:51:13Z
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
    time_lost_per_cycle: 15m
    by: alex
    at: 2026-12-17T20:51:13Z
---
# S-0996 Make better use of horizontal space on the agent page

## Goal

The the Flow/Assistant page does not make good use of available horizontal space. The margins for the page itself are too wide so that the conversation pane doesn't expand as the browser does so much as a lot of empty margin appears. This forces operators to scroll more for long responses making them harder to read.

Additionally - there is too much margin to either side of the text entries in the window itself. Make better use of the empty space, the indentation doesn't need to be that large in order for the operator to differentiate between their entries and the agent's.

## Acceptance criteria
- [ ] Reduce the horizontal margin for the page so that the contents make better use of the additional real estate.
- [ ] Reduce the "gap" to either side of the text entries in the chat pane so that operators don't have to scroll as far if they have more screen real estate.

## Tasks

## Notes
