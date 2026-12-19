---
id: T-4310
type: task
nature: feature
title: flai board gives the validating lane the limit 1 when wip/kanban/board.md sets none, as flai serve does
status: done
parent: S-1013
owner: alex
created: 2026-12-19T03:33:05Z
updated: 2026-12-19T03:52:09Z
transitions:
  - to: ready
    at: 2026-12-19T03:33:08Z
    by: agent-S-1013
  - to: in-progress
    at: 2026-12-19T03:33:09Z
    by: agent-S-1013
  - to: done
    at: 2026-12-19T03:52:09Z
    by: agent-S-1013
stream: S-1013
tags: []
touches: [flai/internal/workitem/board.go, flai/internal/workitem/boardview_test.go]
usage:
  source: log
  seconds: 1140
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 230
      output: 11856
      cache_read: 2064056
      cache_write: 87951
      cost: 1.1483
---

# T-4310 flai board gives the validating lane the limit 1 when wip/kanban/board.md sets none, as flai serve does

## Work

## Done when

## Notes
