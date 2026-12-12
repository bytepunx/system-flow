---
id: T-4015
type: task
nature: feature
title: Describe the Agents settings page in the dashboard design and the user guide
status: done
parent: S-0949
owner: alex
created: 2026-12-11T19:14:29Z
updated: 2026-12-12T23:18:13Z
transitions:
  - to: ready
    at: 2026-12-12T23:13:26Z
    by: agent-S-0949
  - to: in-progress
    at: 2026-12-12T23:13:26Z
    by: agent-S-0949
  - to: done
    at: 2026-12-12T23:18:13Z
    by: agent-S-0949
stream: S-0949
tags: [dashboard]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/system/strategic-agents.md, docs/users/flai.md, design/system/flai-cli.md]
after: [T-4014]
usage:
  source: log
  seconds: 287
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 56
      output: 22945
      cache_read: 4960178
      cache_write: 90285
      cost: 2.0045
---
# T-4015 Describe the Agents settings page in the dashboard design and the user guide

## Work

Rewrite the Agents section of `docs/users/flaiover.md`, and the Settings table's sections for it, for the rail of agents and its pane, and give the page its paragraph in `design/system/flaiover-dashboard.md`. Waits for T-4014, whose page it describes.

## Done when

The `design-routes` and markdown tiers pass under `flai test` on the two documents, and the story's last criterion is met.

## Notes
