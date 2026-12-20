---
id: T-4334
type: task
nature: feature
title: The dashboard design and the flaiover guide describe the Upgrade page
status: done
parent: S-1020
owner: alex
created: 2026-12-19T19:43:55Z
updated: 2026-12-20T04:51:52Z
transitions:
  - to: ready
    at: 2026-12-20T04:46:10Z
    by: agent-S-1020
  - to: in-progress
    at: 2026-12-20T04:46:10Z
    by: agent-S-1020
  - to: done
    at: 2026-12-20T04:51:52Z
    by: agent-S-1020
stream: S-1020
tags: [dashboard]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4333]
usage:
  source: log
  seconds: 342
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 117
      output: 42350
      cache_read: 7830550
      cache_write: 175071
      cost: 3.445
---
# T-4334 The dashboard design and the flaiover guide describe the Upgrade page

## Work

Add a section, `The Upgrade page`, to `design/system/flaiover-dashboard.md`, naming its route so `design-routes.test.ts` finds it, its methods, and its colours; and say in `docs/users/flaiover.md` how to upgrade a project's template from it. Leave a place for the `Blocks` subsection S-1022 writes. It waits for T-4333: it describes the page as built.

## Done when

Both documents describe the page as built, and `design-routes.test.ts` passes.

## Notes
