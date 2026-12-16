---
id: T-4111
type: task
nature: feature
title: flai answers items.match, the work items whose markdown holds every word typed
status: done
parent: S-0971
owner: alex
created: 2026-12-16T05:07:24Z
updated: 2026-12-16T05:40:53Z
transitions:
  - to: ready
    at: 2026-12-16T05:08:07Z
    by: system-flow
  - to: in-progress
    at: 2026-12-16T05:08:08Z
    by: system-flow
  - to: done
    at: 2026-12-16T05:40:53Z
    by: agent-S-0971
stream: S-0971
tags: [cli]
touches: [flai/internal/workitem/match.go, flai/internal/workitem/match_test.go, flai/internal/hostapi/searching.go, flai/internal/hostapi/searching_test.go, flai/internal/guard/guard_tables.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md, design/tech/search.md, flai/internal/hostapi/timing_test.go, docs/users/flai.md]
usage:
  source: log
  seconds: 1965
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2122
      output: 29128
      cache_read: 4941920
      cache_write: 282477
      cost: 3.8369
  strategic:
    - kind: orchestrator
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 11
          cache_read: 27543
          cache_write: 840
          cost: 0.0101
---
# T-4111 flai answers items.match, the work items whose markdown holds every word typed

## Work

Add a read-only host API method, `items.match`, that answers the IDs of the work items a typed search matches. A word matches when it is anywhere in the item's whole markdown file, front matter included, ignoring case, or in the ID or title of an item linked to it: a story's tasks, an epic's stories, a task's story. Every word must match. List it in the guard's reads and in the dashboard's `REQUIRED_METHODS`, and describe it in `flai-cli.md` and `search.md`.

It waits for no task.

## Done when

- `flai hostapi items.match '{"q":"..."}'` answers the matching IDs, uncapped, and tests cover ID, title, body, notes, linked items, several words, and an empty query.
- `flai test` passes on the changed paths.

## Notes
