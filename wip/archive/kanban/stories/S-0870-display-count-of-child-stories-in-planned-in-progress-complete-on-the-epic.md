---
id: S-0870
type: story
nature: improvement
title: Display count of child stories in planned/in-progress/complete on the epic footer
status: done
owner: alex
created: 2026-12-05T19:43:30Z
updated: 2026-12-05T20:49:10Z
transitions:
  - to: ready
    at: 2026-12-05T19:43:36Z
    by: alex
  - to: in-progress
    at: 2026-12-05T19:43:46Z
    by: agent-S-0870
  - to: review
    at: 2026-12-05T20:47:49Z
    by: agent-S-0870
  - to: done
    at: 2026-12-05T20:49:10Z
    by: orchestrator
tags: [dashboard]
touches: [flaiover/src, docs/users/flai.md, flai/internal/workitem/boardview.go, flai/internal/workitem/boardview_test.go, design/components/flaiover/src/lib/components/BoardCard.examples.json, design/system/flaiover-dashboard.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3856
  priced_by: harness
  turns:
    - day: 2026-12-05
      ceremony: 1
      test_runs: 1
      work: 213
  models:
    - model: claude-opus-5-5
      input: 440
      output: 40627
      cache_read: 61732153
      cache_write: 335893
      cost: 15.8479
  strategic:
    - kind: orchestrator
      seconds: 110
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 29
          output: 311
          cache_read: 859319
          cache_write: 136648
          cost: 0.3265
        - model: claude-sonnet-5-5
          input: 12
          output: 80
          cache_read: 145306
          cache_write: 39241
          cost: 0.1531
---
# S-0870 Display count of child stories in planned/in-progress/complete on the epic footer

## Goal

At the bottom right of the epic, show the total number of child stories, then the counts of stories that are ready, in progress, and completed (`#: #|#|#`) so that it is easy for an operator to understand where an epic is in terms of its completion.

## Acceptance criteria
- [x] Epic cards with stories show a set of 3 numbers similar to how the columns work that indicate how many of the epics stories there are total, then how many of each are in ready, in progress, or completed. The first number acts as a total number of stories ready for work while the other three show where each is in terms of the process.

## Tasks
- T-3709 flai gives each epic's board card its stories counted: total, ready, in progress, done
- T-3710 The epic's board card shows its stories as total: ready|in progress|done at the bottom right

## Notes

### Accepted by the orchestrator

- Verified: fdfdb646137724db8d5452de5d1698b70a2a78ac
- At: 2026-12-05T20:49:10Z

Verdict: pass — close-out passed every step at fdfdb646; the epic card renders total: ready|in progress|done at the bottom right from counts flai's board view gives it.
- 1: flai/internal/workitem/boardview.go, flai/internal/workitem/boardview_test.go, flaiover/src/lib/server/board.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, flaiover/src/lib/server/repo-channel.test.ts, design/components/flaiover/src/lib/components/BoardCard.examples.json, docs/users/flai.md, design/system/flaiover-dashboard.md
