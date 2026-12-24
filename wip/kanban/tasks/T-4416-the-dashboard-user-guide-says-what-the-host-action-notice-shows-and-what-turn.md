---
id: T-4416
type: task
nature: improvement
title: The dashboard user guide says what the host action notice shows and what Turn on does
status: done
parent: S-1037
owner: alex
created: 2026-12-23T03:56:35Z
updated: 2026-12-24T17:08:01Z
transitions:
  - to: ready
    at: 2026-12-24T17:07:01Z
    by: agent-S-1037
  - to: in-progress
    at: 2026-12-24T17:07:01Z
    by: agent-S-1037
  - to: done
    at: 2026-12-24T17:08:01Z
    by: agent-S-1037
stream: S-1037
tags: [docs]
touches: [docs/users/flaiover.md, design/system/flaiover-dashboard.md]
after: [T-4415]
usage:
  source: log
  seconds: 60
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 53
      output: 5035
      cache_read: 1027307
      cache_write: 25704
      cost: 0.4716
---
# T-4416 The dashboard user guide says what the host action notice shows and what Turn on does

## Work

Criterion 4, docs. It waits for T-4414 and T-4415, whose pages it describes.

- `docs/users/flaiover.md`: where it tells the operator to run `flai serve enable <action>` from one of these pages, say the page shows **Turn on** while `settings` is on, and which host actions stay in a shell.

## Done when

- The guide says what the pages do.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
