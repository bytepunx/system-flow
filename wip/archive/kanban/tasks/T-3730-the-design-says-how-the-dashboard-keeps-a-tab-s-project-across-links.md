---
id: T-3730
type: task
nature: feature
title: The design says how the dashboard keeps a tab's project across links
status: done
parent: S-0878
owner: alex
created: 2026-12-07T20:03:14Z
updated: 2026-12-07T20:26:47Z
transitions:
  - to: ready
    at: 2026-12-07T20:03:35Z
    by: agent-S-0878
  - to: in-progress
    at: 2026-12-07T20:26:21Z
    by: agent-S-0878
  - to: done
    at: 2026-12-07T20:26:47Z
    by: agent-S-0878
stream: S-0878
tags: []
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-3729, T-3731, T-3732]
usage:
  source: log
  seconds: 26
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 17
      output: 3830
      cache_read: 519454
      cache_write: 21952
      cost: 0.3182
  strategic:
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 6
          cache_read: 14456
          cache_write: 699
          cost: 0.005
---
# T-3730 The design says how the dashboard keeps a tab's project across links

## Work

Waits for T-3729, whose code it describes. In `design/system/flaiover-dashboard.md` § One dashboard for every project (S-0080), the bullet "Choosing a project, client-side" says only nav links carry `?project=`. Say instead that every same-origin link the dashboard draws, and the address bar after every navigation, carry the tab's project (S-0878), through `$lib/projectlinks.ts`, and why: a reload, a new tab, or a copied link otherwise fell back to the project last picked in any tab. Bump `updated`.

## Done when

- The section describes what T-3729 built, and the markdown lint passes.

## Notes
