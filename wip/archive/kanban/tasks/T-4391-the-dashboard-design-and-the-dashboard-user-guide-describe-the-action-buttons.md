---
id: T-4391
type: task
nature: feature
title: The dashboard design and the dashboard user guide describe the action buttons, how each run is followed, and the host action gate
status: done
parent: S-1032
owner: alex
created: 2026-12-23T03:52:07Z
updated: 2026-12-24T07:11:30Z
transitions:
  - to: ready
    at: 2026-12-24T07:08:18Z
    by: system-flow
  - to: in-progress
    at: 2026-12-24T07:08:19Z
    by: system-flow
  - to: done
    at: 2026-12-24T07:11:30Z
    by: agent-S-1032
stream: S-1032
tags: [docs]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4389, T-4390]
usage:
  source: log
  seconds: 191
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 118
      output: 13062
      cache_read: 2273273
      cache_write: 63875
      cost: 1.1001
---
# T-4391 The dashboard design and the dashboard user guide describe the action buttons, how each run is followed, and the host action gate

## Work

Criterion 6. It waits for T-4389 and T-4390, whose behaviour it describes.

- `design/system/flaiover-dashboard.md`: in the actions section S-1030 adds, describe `ActionButton.svelte`, `Actions.svelte`, the `/api/actions` route, and the followers.
- `docs/users/flaiover.md`: what the operator sees on a thread, the review page, and the inbox, and what **Turn on** does.

## Done when

- Both documents say what the code does.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
