---
id: T-3699
type: task
nature: feature
title: board.get gives each story card the rebase step it is on
status: done
parent: S-0867
owner: alex
created: 2026-12-03T20:51:16Z
updated: 2026-12-03T21:16:32Z
transitions:
  - to: ready
    at: 2026-12-03T20:52:10Z
    by: agent-S-0867
  - to: in-progress
    at: 2026-12-03T20:52:11Z
    by: agent-S-0867
  - to: done
    at: 2026-12-03T21:16:32Z
    by: agent-S-0867
stream: S-0867
tags: []
touches: [flai/internal/workitem/boardview.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/board_rebase.go, flai/internal/hostapi/board_rebase_test.go]
usage:
  source: log
  seconds: 1461
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 73
      output: 24045
      cache_read: 4952592
      cache_write: 193850
      cost: 2.5771
  strategic:
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 5
          cache_read: 17145
          cache_write: 514
          cost: 0.0058
---
# T-3699 board.get gives each story card the rebase step it is on

## Work

`workitem.BoardCard` gains `rebase`, left out when empty: `{step, tier, round, rounds, job}`. The host's `board.get` (`flai/internal/hostapi/hostapi.go`, where it fills `undoes_main`) fills it in a new `board_rebase.go` from `closeout.Status(cacheDir, id)` for each story: a resolve job running at its rebase gives `rebasing`; at its close-out, `closing out`, with the tier running and the round; a story in progress whose last resolve job ended `sent back` with conflicts, while that job's thread is open, gives `resolving conflicts`; one sent back for a failed step gives `fixing <stopped_at>`. Any other story has none. It waits for no task: first layer.

## Done when

- A behaviour test covers each of the four steps and a story with none.
- `flai test` on the changed paths passes.

## Notes
