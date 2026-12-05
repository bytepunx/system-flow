---
id: T-3709
type: task
nature: feature
title: "flai gives each epic's board card its stories counted: total, ready, in progress, done"
status: done
parent: S-0870
owner: alex
created: 2026-12-05T19:45:33Z
updated: 2026-12-05T19:57:23Z
transitions:
  - to: ready
    at: 2026-12-05T19:46:23Z
    by: agent-S-0870
  - to: in-progress
    at: 2026-12-05T19:46:23Z
    by: agent-S-0870
  - to: done
    at: 2026-12-05T19:57:23Z
    by: agent-S-0870
stream: S-0870
tags: []
touches: [flai/internal/workitem/boardview.go, flai/internal/workitem/boardview_test.go, docs/users/flai.md]
usage:
  source: log
  seconds: 660
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 14
      output: 1247
      cache_read: 1894848
      cache_write: 10310
      cost: 0.4864
---
# T-3709 flai gives each epic's board card its stories counted: total, ready, in progress, done

## Work

`NewBoardView` gives an epic's card `stories`, a `StorySummary` of its child stories read from every item given, archived ones included, so that accepted stories count: `total` (every story but a cancelled one), `ready` (in the pull's source), `in_progress` (in a state of kind active or waiting), and `done` (in a state of kind accepted). Absent when the epic has no story. A test covers the counts under the baseline and under a renamed workflow. `docs/users/flai.md` names the field beside `epic` for `flai board --json`.

Waits for nothing: it is the first layer.

## Done when

- `flai board --all --json` and `board.get` give each epic with stories `stories` with the four counts, archived done stories counted and cancelled ones left out.
- The workitem tests pass.

## Notes
