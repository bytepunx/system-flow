---
id: S-0942
type: story
nature: feature
title: The web-app client code should hot reload from new flaiover dashboard deployments
status: backlog
owner: alex
created: 2026-12-11T17:59:50Z
updated: 2026-12-11T17:59:50Z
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
    time_lost_per_cycle: 1h
    by: alex
    at: 2026-12-11T17:59:50Z
---
# S-0942 The web-app client code should hot reload from new flaiover dashboard deployments

## Goal

Right now, after the dashboard container is updated, the web app's client code remains the same. This can cause a number of staleness issues to occur. Even worse, a simple refresh is often not enough to fetch the latest from the new container.

The client resources (typescript/javascript, html, css, image resources, etc.) should automatically reload from the flaiover dashboard container when a new version is deployed.

## Acceptance criteria
- [ ] Stale resources on the client are detected and reloaded from the server without the user needing to hard-refresh the browser on their own.

## Tasks

## Notes
