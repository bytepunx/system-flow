---
id: T-4072
type: task
nature: improvement
title: Say in the dashboard's design and user docs that Issues is in the rail's Flow group
status: done
parent: S-0964
owner: alex
created: 2026-12-14T20:29:30Z
updated: 2026-12-14T20:32:52Z
transitions:
  - to: ready
    at: 2026-12-14T20:32:47Z
    by: agent-S-0964
  - to: in-progress
    at: 2026-12-14T20:32:47Z
    by: agent-S-0964
  - to: done
    at: 2026-12-14T20:32:52Z
    by: agent-S-0964
stream: S-0964
tags: [dashboard, docs]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4070]
usage:
  source: log
  seconds: 5
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 272
      cache_read: 267514
      cache_write: 3150
      cost: 0.0842
---
# T-4072 Say in the dashboard's design and user docs that Issues is in the rail's Flow group

## Work

In `design/system/flaiover-dashboard.md`, rewrite the rail table's Flow row to list Issues (`/docs/design/issues/summary.md`, S-0964) after Inbox, drop Issues from the Documentation row, and change the `/docs/<path>` row's "the rail's Documentation › Issues entry" to name Flow › Issues.

In `docs/users/flaiover.md`, rewrite the rail table's Flow row to list Issues after Inbox, drop Issues from the Documentation row, and change the Docs section's "The rail's Documentation group opens it at three places" so that Documentation opens System and Conventions, and Flow's Issues opens `design/issues/summary.md`.

Waits for T-4070, which the story's agent wrote at the same time and which touches both files: this task duplicates its docs part, and is proposed for cancellation on the plan's thread once T-4070 is done.

## Done when

- Neither document places Issues in the Documentation group, and both list it in Flow after Inbox.
- `flai check --strict` and the markdown lint pass on both files.

## Notes
