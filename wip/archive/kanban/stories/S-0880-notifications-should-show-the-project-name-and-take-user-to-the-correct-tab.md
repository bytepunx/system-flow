---
id: S-0880
type: story
nature: improvement
title: Notifications should show the project name and take user to the correct tab
status: done
owner: alex
created: 2026-12-07T23:15:13Z
updated: 2026-12-07T23:28:32Z
transitions:
  - to: ready
    at: 2026-12-07T23:15:14Z
    by: alex
  - to: in-progress
    at: 2026-12-07T23:15:35Z
    by: agent-S-0880
  - to: review
    at: 2026-12-07T23:27:28Z
    by: agent-S-0880
  - to: done
    at: 2026-12-07T23:28:32Z
    by: orchestrator
tags: []
touches: [flaiover/src, design/system/flaiover-dashboard.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 722
  priced_by: harness
  turns:
    - day: 2026-12-07
      ceremony: 2
      work: 61
  models:
    - model: claude-opus-5-5
      input: 132
      output: 18175
      cache_read: 14124913
      cache_write: 239090
      cost: 5.1017
  strategic:
    - kind: orchestrator
      seconds: 64
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 22
          output: 241
          cache_read: 676321
          cache_write: 99168
          cost: 0.2556
        - model: claude-sonnet-5-5
          input: 2
          output: 24
          cache_read: 0
          cache_write: 13484
          cost: 0.0112
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: alex
    at: 2026-12-07T23:15:13Z
---
# S-0880 Notifications should show the project name and take user to the correct tab

## Goal

When flaiover pops up a notification, it should include the project's full name and clicking the notification should take the operator to the proper page/tab.

## Acceptance criteria
- [x] Notifications contain the project's full name (either in the header or in place of the URL)
- [x] Clicking a notification should take the operator to the appropriate page/tab

## Tasks
- T-3735 Desktop notifications name the project and open the entry's page in its tab on a click

## Notes

### Accepted by the orchestrator

- Verified: 122adde52dfc04ddb47b609b571a21ea2e901ce6
- At: 2026-12-07T23:28:32Z

Verdict: pass at 122adde52dfc04ddb47b609b571a21ea2e901ce6
- 1: flaiover/src/lib/inbox.svelte.ts, flaiover/src/lib/inbox.svelte.test.ts, design/system/flaiover-dashboard.md
- 2: flaiover/src/lib/inbox.svelte.ts, flaiover/src/lib/inbox.svelte.test.ts, design/system/flaiover-dashboard.md
