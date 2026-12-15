---
id: S-0968
type: story
nature: improvement
title: Change the orchestrator's chron format to a duration frequency
status: backlog
owner: alex
created: 2026-12-15T19:09:42Z
updated: 2026-12-15T19:09:42Z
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
    time_lost_per_cycle: 1h
    by: alex
    at: 2026-12-15T19:09:42Z
---
# S-0968 Change the orchestrator's chron format to a duration frequency

## Goal

Presently, the Orchestrator takes a chron string for scheduling that is opaque and unfamiliar to most people who don't memorize esoteric string formats.

Instead, we should allow the same type of duration notation that we currently accept in other places (m - minute, h - hour, d - day, w - week). If the operator wants quiet periods (to control cost), there should be a secondary input that takes a span of times (in their local time) when the orchestrator should go dormant.

The backend can translate these into a cron schedule format if desired/needed.

## Acceptance criteria
- [ ] The orchestrator takes a duration based specifier for schedule frequency rather than a cron job
- [ ] The orchestrator takes a time span in local time (24h format) during which the orchestrator should not be "woken" up to allow operators the opportunity to control cost.

## Tasks

## Notes
