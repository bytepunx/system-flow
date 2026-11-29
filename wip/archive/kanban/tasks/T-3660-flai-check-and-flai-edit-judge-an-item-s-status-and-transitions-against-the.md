---
id: T-3660
type: task
nature: remediation
title: flai check and flai edit judge an item's status and transitions against the project's workflow, not the baseline's
status: done
parent: S-0815
owner: alex
created: 2026-11-28T23:26:16Z
updated: 2026-11-28T23:42:32Z
transitions:
  - to: ready
    at: 2026-11-28T23:26:21Z
    by: agent-S-0815
  - to: in-progress
    at: 2026-11-28T23:26:21Z
    by: agent-S-0815
  - to: done
    at: 2026-11-28T23:42:32Z
    by: agent-S-0815
stream: S-0815
tags: []
touches: [flai/internal/workitem/item.go, flai/internal/workitem/repo.go, flai/internal/workitem/create.go, flai/internal/check/check_items.go, flai/internal/itemedit/itemedit.go, flai/internal/itemedit/forecasts.go, flai/internal/workitem/workitem_test.go]
usage:
  source: log
  seconds: 971
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 15
      output: 163
      cache_read: 2274250
      cache_write: 6743
      cost: 0.8799
---

# T-3660 flai check and flai edit judge an item's status and transitions against the project's workflow, not the baseline's

## Work

## Done when

## Notes
