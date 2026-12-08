---
id: T-3755
type: task
nature: improvement
title: Say in the dashboard's design and user docs that checks settings and a story's checks panel are the project's
status: done
parent: S-0887
owner: alex
created: 2026-12-08T03:16:55Z
updated: 2026-12-08T07:03:52Z
transitions:
  - to: ready
    at: 2026-12-08T07:03:04Z
    by: system-flow
  - to: in-progress
    at: 2026-12-08T07:03:04Z
    by: system-flow
  - to: done
    at: 2026-12-08T07:03:52Z
    by: agent-S-0887
stream: S-0887
tags: [flaiover]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-3752, T-3753]
usage:
  source: log
  seconds: 48
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 45
      output: 13399
      cache_read: 3294931
      cache_write: 92485
      cost: 1.5294
---
# T-3755 Say in the dashboard's design and user docs that checks settings and a story's checks panel are the project's

## Work

Write only the parts the story's Notes name as this story's:

- `design/system/flaiover-dashboard.md` § API (S-0011): the checks endpoints' lines, and the Features page's checks section where it is described.
- `docs/users/flaiover.md`: the paragraph on the checks settings and the review page's checks panel.

Waits for T-3752 and T-3753: it describes the page and the panel they build.

## Done when

- Both say the checks settings and the checks panel show and change the project's own checks, timeout, and run.
- The markdown lint and the `design-routes` tier pass on the changed files.

## Notes
