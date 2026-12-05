---
id: S-0873
type: story
nature: improvement
title: Show the card ID at the top of the right click menu that spawned it
status: backlog
owner: alex
created: 2026-12-05T20:12:55Z
updated: 2026-12-05T20:12:55Z
transitions: []
tags: [dashboard]
touches: [flaiover/src]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
---
# S-0873 Show the card ID at the top of the right click menu that spawned it

## Goal

The right-click menu can be 'spawned' from a right click on a card that can shift underneath it if the board has a temporary notification that appears. To remedy this, lets put the owning card's ID at the top of the menu so that it's clear which card the menu is related to.

## Acceptance criteria
- [ ] All right-click menus spawned from a card show it's ID at the top (i.e. `S-0001` or `E-0212`)

## Tasks

## Notes
