---
id: T-3734
type: task
nature: improvement
title: Document the Issues page's story creation in the dashboard design and the operator guide
status: done
parent: S-0879
owner: alex
created: 2026-12-07T23:10:12Z
updated: 2026-12-07T23:15:00Z
transitions:
  - to: ready
    at: 2026-12-07T23:10:36Z
    by: agent-S-0879
  - to: in-progress
    at: 2026-12-07T23:10:36Z
    by: agent-S-0879
  - to: done
    at: 2026-12-07T23:15:00Z
    by: agent-S-0879
stream: S-0879
tags: [dashboard, docs]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
usage:
  source: log
  seconds: 264
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 18
      output: 4374
      cache_read: 1301627
      cache_write: 46198
      cost: 0.6753
---
# T-3734 Document the Issues page's story creation in the dashboard design and the operator guide

## Work

Describe the Issues page's picker (T-3733) in `design/system/flaiover-dashboard.md`, on the `/docs/<path>` row, with the APIs it calls, and in `docs/users/flaiover.md` § Docs, beside where the rail's Issues entry is described: what is listed, the select all / none toggle, and that **Create Story for Selected Issues** makes one backlog story per selected issue, as accepting a story with issues checked does.

Waits for nothing: it describes the behaviour the story's criteria fix, and touches no path T-3733 touches.

## Done when

- Both documents describe the picker, in the present tense, with no forward reference.
- The markdown lint passes on both.

## Notes
