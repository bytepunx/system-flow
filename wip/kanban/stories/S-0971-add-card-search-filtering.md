---
id: S-0971
type: story
nature: feature
title: Add card search filtering
status: backlog
owner: alex
created: 2026-12-16T05:05:34Z
updated: 2026-12-16T05:05:34Z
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
    time_lost_per_cycle: 15m
    by: alex
    at: 2026-12-16T05:05:34Z
---
# S-0971 Add card search filtering

## Goal

In boards with a lot of stories, it is difficult to locate the one you are looking for.

Add a search filter beneath the epic filter in the `Legends, filters and agent activity` pane that actively filters stories based on what has been typed. Match against the entire markdown document so that any hits on the card id, title, body, associated stories, tasks, or notes can be made. If the epic filter has been set, these two filters should both take effect.

## Acceptance criteria
- [ ] a search criteria bar appears below/after the epic filter
- [ ] as the user types, after a brief debounce period, run a search for their entries and hide all cards not matching the cards searched for
- [ ] the epic filter, type filter, and nature filter should all still be in effect against whatever cards might match the search bar's contents

## Tasks

## Notes
