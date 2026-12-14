---
id: T-4095
type: task
nature: improvement
title: Describe the review page's Committed with acceptance section in the design and the user guide
status: done
parent: S-0967
owner: alex
created: 2026-12-14T20:42:27Z
updated: 2026-12-14T23:04:53Z
transitions:
  - to: ready
    at: 2026-12-14T23:04:29Z
    by: agent-S-0967
  - to: in-progress
    at: 2026-12-14T23:04:29Z
    by: agent-S-0967
  - to: done
    at: 2026-12-14T23:04:53Z
    by: agent-S-0967
stream: S-0967
tags: [dashboard, docs]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4094]
usage:
  source: log
  seconds: 24
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 16
      output: 3004
      cache_read: 1214133
      cache_write: 51003
      cost: 0.6872
  strategic:
    - kind: orchestrator
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 10
          cache_read: 32601
          cache_write: 820
          cost: 0.0118
---
# T-4095 Describe the review page's Committed with acceptance section in the design and the user guide

## Work

In `design/system/flaiover-dashboard.md`, in the `/review/:id` row of the Views table, say that the Acceptance block shows how many of the main checkout's uncommitted files the acceptance commits, linking to the section that lists them. Add **Committed with acceptance** last to the sidebar's entries, after Verification, shown while the acceptance preview lists such files.

In `docs/users/flaiover.md`, in the review page's **What blocks acceptance.** paragraph, say that the box counts the files the acceptance commits and that they are listed in their own section at the end of the page. Add a last row, Committed with acceptance, to the sections table: the main checkout's uncommitted files under `wip/`, `design/`, and the shared paths that the acceptance commits with the story, which may have nothing to do with it; not shown when there are none.

Waits for T-4094, since it describes the section, its place, and the count line as T-4094 builds them.

## Done when

- Both documents describe the section and the count line as the page shows them.
- Each document's `updated` date is bumped.
- The markdown lint passes on both files.

## Notes
