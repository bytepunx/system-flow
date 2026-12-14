---
id: T-4070
type: task
nature: improvement
title: Move the Issues page from the Documentation group to Flow, after Inbox
status: done
parent: S-0964
owner: alex
created: 2026-12-14T20:29:25Z
updated: 2026-12-14T20:32:08Z
transitions:
  - to: ready
    at: 2026-12-14T20:29:33Z
    by: agent-S-0964
  - to: in-progress
    at: 2026-12-14T20:29:34Z
    by: agent-S-0964
  - to: done
    at: 2026-12-14T20:32:08Z
    by: agent-S-0964
stream: S-0964
tags: []
touches: [flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
usage:
  source: log
  seconds: 154
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 37
      output: 4505
      cache_read: 4433292
      cache_write: 52207
      cost: 1.3946
---
# T-4070 Move the Issues page from the Documentation group to Flow, after Inbox

## Work

Move the Issues page (`key: 'issues'`, `/docs/design/issues`, opening `design/issues/summary.md`) out of the Documentation group of `SITE_MENU` in `flaiover/src/lib/sitemenu.ts` and into Flow, directly after Inbox. The page keeps its key, icon, path, and href. Since `locate` walks the groups in order and Flow comes first, every path under `/docs/design/issues` then locates to Flow's Issues, while the rest of `/docs` stays Documentation's. Update the rail tests in `flaiover/src/lib/sitemenu.test.ts`, the rail table in `design/system/flaiover-dashboard.md`, and the rail table and Docs section in `docs/users/flaiover.md`.

It waits for no task: it is the story's only one.

## Done when

- Documentation lists System, Conventions, ADRs, and Search, and no Issues.
- Flow lists Board, Assistant, Inbox, Issues, Charts, and Workflow, in that order.
- `locate` places `/docs/design/issues/summary.md` and an issue file under Flow's Issues page, and a test asserts it.
- The design and user docs describe the new rail.
- `flai test` passes on the changed paths.

## Notes
