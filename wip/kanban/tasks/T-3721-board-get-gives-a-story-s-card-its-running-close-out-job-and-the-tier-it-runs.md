---
id: T-3721
type: task
nature: improvement
title: board.get gives a story's card its running close-out job and the tier it runs
status: done
parent: S-0874
owner: alex
created: 2026-12-05T20:31:12Z
updated: 2026-12-05T20:46:37Z
transitions:
  - to: ready
    at: 2026-12-05T20:31:49Z
    by: agent-S-0874
  - to: in-progress
    at: 2026-12-05T20:31:50Z
    by: agent-S-0874
  - to: done
    at: 2026-12-05T20:46:37Z
    by: agent-S-0874
stream: S-0874
tags: [cli]
touches: [flai/internal/workitem/boardview.go, flai/internal/hostapi/board_rebase.go, flai/internal/hostapi/board_rebase_test.go]
usage:
  source: log
  seconds: 858
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 38
      output: 240
      cache_read: 2007495
      cache_write: 129968
      cost: 0.834
---
# T-3721 board.get gives a story's card its running close-out job and the tier it runs

## Work

A story's card says nothing while its own close-out job (`closeout.KindCloseOut`, the job the story's agent asks for with `verify`) runs; only rebase and resolve's close-out shows, as `rebase.step` `closing out` (S-0867). Give the card a field `closeout` (`workitem.CardCloseOut`: `job`, the job's ID, and `tier`, the tier its log says runs, empty before the first), set by `board.get` beside `rebase` for each story card in a state of kind active or waiting while the story's newest job is a close-out that runs, as `closeout.ReadJob` and `closeout.Status` read it. A story whose rebase and resolve job runs keeps `rebase` and gets no `closeout`.

## Done when

- A test of `flai/internal/hostapi` shows a story with a running close-out job gets `closeout` with its job and tier, one whose close-out ended gets none, and one in rebase and resolve gets `rebase` and no `closeout`.
- `flai test` passes on the changed paths.

## Notes
