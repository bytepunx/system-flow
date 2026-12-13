---
id: T-4047
type: task
nature: feature
title: Describe the assistant's page and its prompt editor in the dashboard design and the user guide
status: done
parent: S-0956
owner: alex
created: 2026-12-11T19:17:15Z
updated: 2026-12-13T02:00:57Z
transitions:
  - to: ready
    at: 2026-12-13T01:56:33Z
    by: agent-S-0956
  - to: in-progress
    at: 2026-12-13T01:56:33Z
    by: agent-S-0956
  - to: done
    at: 2026-12-13T02:00:57Z
    by: agent-S-0956
stream: S-0956
tags: [dashboard]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4046]
usage:
  source: log
  seconds: 264
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 65
      output: 19572
      cache_read: 4305792
      cache_write: 105026
      cost: 1.902
---
# T-4047 Describe the assistant's page and its prompt editor in the dashboard design and the user guide

## Work

Give the assistant's page its paragraph in `design/system/flaiover-dashboard.md`, with the `/workflow/assistant` route the design-routes test reads, and a section of its own in `docs/users/flaiover.md`, saying what the prompt editor saves and that the baseline is never edited there. Waits for T-4046, whose page it describes.

## Done when

The `design-routes` and markdown tiers pass under `flai test` on the two documents, and the story's last criterion is met.

## Notes
