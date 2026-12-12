---
id: T-4012
type: task
nature: feature
title: Walk the Harnesses page end to end and describe it in the dashboard design and the user guide
status: done
parent: S-0948
owner: alex
created: 2026-12-11T19:14:14Z
updated: 2026-12-12T22:44:18Z
transitions:
  - to: ready
    at: 2026-12-12T22:34:29Z
    by: agent-S-0948
  - to: in-progress
    at: 2026-12-12T22:34:29Z
    by: agent-S-0948
  - to: done
    at: 2026-12-12T22:44:18Z
    by: agent-S-0948
stream: S-0948
tags: [dashboard]
touches: [flaiover/e2e/harnesses.e2e.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4011]
usage:
  source: log
  seconds: 589
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 60
      output: 28982
      cache_read: 5761152
      cache_write: 109261
      cost: 2.3727
---
# T-4012 Walk the Harnesses page end to end and describe it in the dashboard design and the user guide

## Work

Write `flaiover/e2e/harnesses.e2e.ts`: open the page, add a harness, clone it, disable it, test it, and see Delete refused for `Claude Code (Default)` while the default agent uses it. Rewrite the Harnesses section of `docs/users/flaiover.md` and give the page its paragraph in `design/system/flaiover-dashboard.md`. Waits for T-4011, whose page it walks and describes.

## Done when

The end-to-end test passes, the `design-routes` and markdown tiers pass under `flai test` on the documents, and the story's last criterion is met.

## Notes
