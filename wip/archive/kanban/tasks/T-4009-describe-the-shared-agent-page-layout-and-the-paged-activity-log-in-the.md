---
id: T-4009
type: task
nature: feature
title: Describe the shared agent page layout and the paged activity log in the dashboard design and the user guide
status: done
parent: S-0947
owner: alex
created: 2026-12-11T19:13:57Z
updated: 2026-12-11T20:14:17Z
transitions:
  - to: ready
    at: 2026-12-11T19:46:26Z
    by: agent-S-0947
  - to: in-progress
    at: 2026-12-11T19:46:26Z
    by: agent-S-0947
  - to: done
    at: 2026-12-11T20:14:17Z
    by: agent-S-0947
stream: S-0947
tags: [dashboard]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4006]
usage:
  source: log
  seconds: 1624
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 84
      output: 529
      cache_read: 5333292
      cache_write: 138189
      cost: 2.1813
---
# T-4009 Describe the shared agent page layout and the paged activity log in the dashboard design and the user guide

## Work

Rewrite the strategic agents' pages section of `design/system/flaiover-dashboard.md` for the shared layout, its tabs, and the activity log's paging, and the Planner, Orchestrator, and Analyzer sections of `docs/users/flaiover.md` to match, leaving the Harnesses and Agents sections to their stories. Waits for T-4007 and T-4008, whose pages it describes.

## Done when

The `design-routes` and markdown tiers pass under `flai test` on the two documents, and the story's last criterion is met.

## Notes
