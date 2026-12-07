---
id: S-0878
type: story
nature: remediation
title: The project argument in the query string is not kept across all URLs in the web client
status: backlog
owner: alex
created: 2026-12-07T20:01:13Z
updated: 2026-12-07T20:01:13Z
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
    time_lost_per_cycle: 5m
    by: alex
    at: 2026-12-07T20:01:13Z
---
# S-0878 The project argument in the query string is not kept across all URLs in the web client

## Goal

When following a link from the board, the URL does not carry the query parameter specifying the project through to new pages. This results in operators attempting to follow a link for one project getting redirected to content in another project.

The query parameter needs to carry through all URLs/links/API calls so that the operator can consistently work within the project they have open in a browser tab.

## Acceptance criteria
- [ ] Links/Actions/API calls always include the project the call is being made for
- [ ] The browser client app should include the query parameter setting the project consistently through the app.

## Tasks

## Notes
