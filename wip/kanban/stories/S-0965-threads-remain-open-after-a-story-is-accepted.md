---
id: S-0965
type: story
nature: remediation
title: Threads remain open after a story is accepted
status: backlog
owner: alex
created: 2026-12-14T20:25:45Z
updated: 2026-12-14T20:25:45Z
transitions: []
tags: [cli]
touches: [flai/cmd]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: alex
    at: 2026-12-14T20:25:45Z
---
# S-0965 Threads remain open after a story is accepted

## Goal

All open threads related to a story should close when a story's review is accepted or if the story is cancelled. There is no point in keeping open threads on a story that is done, published, or cancelled.

## Acceptance criteria
- [ ] When a story is accepted, published, or cancelled, all threads that were still open on it are closed and removed from the inbox
- [ ] All threads in the inbox with a cancelled, published, or archived story are closed for this project.

## Tasks

## Notes
