---
id: S-0870
type: story
nature: improvement
title: Display count of child stories in planned/in-progress/complete on the epic footer
status: in-progress
owner: alex
created: 2026-12-05T19:43:30Z
updated: 2026-12-05T20:00:57Z
transitions:
  - to: ready
    at: 2026-12-05T19:43:36Z
    by: alex
  - to: in-progress
    at: 2026-12-05T19:43:46Z
    by: agent-S-0870
tags: [dashboard]
touches: [flaiover/src, docs/users/flai.md, flai/internal/workitem/boardview.go, flai/internal/workitem/boardview_test.go, design/components/flaiover/src/lib/components/BoardCard.examples.json, design/system/flaiover-dashboard.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1028
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-05
      test_runs: 1
      work: 54
  models:
    - model: claude-opus-5-5
      input: 116
      output: 773
      cache_read: 11851158
      cache_write: 258817
      cost: 4.7213
  strategic:
    - kind: orchestrator
      seconds: 11
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 5
          output: 35
          cache_read: 116953
          cache_write: 37650
          cost: 0.0506
---
# S-0870 Display count of child stories in planned/in-progress/complete on the epic footer

## Goal

At the bottom right of the epic, show the total number of child stories, then the counts of stories that are ready, in progress, and completed (`#: #|#|#`) so that it is easy for an operator to understand where an epic is in terms of its completion.

## Acceptance criteria
- [ ] Epic cards with stories show a set of 3 numbers similar to how the columns work that indicate how many of the epics stories there are total, then how many of each are in ready, in progress, or completed. The first number acts as a total number of stories ready for work while the other three show where each is in terms of the process.

## Tasks
- T-3709 flai gives each epic's board card its stories counted: total, ready, in progress, done
- T-3710 The epic's board card shows its stories as total: ready|in progress|done at the bottom right

## Notes
