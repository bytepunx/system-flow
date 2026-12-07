---
id: T-3737
type: task
nature: feature
title: Describe the Issues page's Create Story column in the design and user docs
status: done
parent: S-0881
owner: alex
created: 2026-12-07T23:37:16Z
updated: 2026-12-07T23:50:57Z
transitions:
  - to: ready
    at: 2026-12-07T23:37:37Z
    by: agent-S-0881
  - to: in-progress
    at: 2026-12-07T23:37:37Z
    by: agent-S-0881
  - to: done
    at: 2026-12-07T23:50:57Z
    by: agent-S-0881
stream: S-0881
tags: []
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
usage:
  source: log
  seconds: 800
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 24
      output: 8600
      cache_read: 1405430
      cache_write: 54236
      cost: 0.8349
---
# T-3737 Describe the Issues page's Create Story column in the design and user docs

## Work

Rewrite the Issues page's description in `design/system/flaiover-dashboard.md` (the `/docs/<path>` row) and `docs/users/flaiover.md` so it says the summary table gains a `Create Story` column of checkboxes rather than a separate Issues section above it. No `after` on T-3736: it touches only these two files, so it runs in the same layer.

## Done when

- Both documents describe the column, the select toggle, and the create button as built, and name S-0881.

## Notes
