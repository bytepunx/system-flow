---
id: T-3906
type: task
nature: feature
title: board.get's story card carries the story's running kluster job and checks run, with a test
status: done
parent: S-0921
owner: alex
created: 2026-12-09T17:21:40Z
updated: 2026-12-09T18:11:10Z
transitions:
  - to: ready
    at: 2026-12-09T17:56:10Z
    by: agent-S-0921
  - to: in-progress
    at: 2026-12-09T17:56:12Z
    by: agent-S-0921
  - to: done
    at: 2026-12-09T18:11:09Z
    by: agent-S-0921
stream: S-0921
tags: [flai, hostapi]
touches: [flai/internal/checksstate/checksstate.go, flai/internal/checksstate/checksstate_test.go, flai/internal/serve/checks.go, flai/internal/workitem/boardview.go, flai/internal/workitem/boardview_test.go, flai/internal/hostapi/board_rebase.go, flai/internal/hostapi/board_rebase_test.go]
after: [T-3905]
usage:
  source: log
  seconds: 897
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 270
      output: 24400
      cache_read: 4200246
      cache_write: 134877
      cost: 2.1454
---
# T-3906 board.get's story card carries the story's running kluster job and checks run, with a test

## Work

Build the card fields [ADR-0357](../../../design/adrs/0357-a-story-s-card-names-its-running-deploy-and-checks-run-flai-serve-tells-the.md) §1 names; it waits for T-3905 because their names and shape are that ADR's.

- Move the checks run's state type and its read out of `flai/internal/serve/checks.go` into a new package, `flai/internal/checksstate`, that `hostapi` and `serve` can both import (`serve` imports `hostapi`, so `hostapi` cannot import `serve`): `CheckStep`, `ChecksRun`, the folder `.flai-cache/checks`, the state's path, its read, and a function that says whether a run is live (its state says running and the PID it names is alive). Keep `serve`'s names as aliases or thin wrappers so its callers and `flai/cmd` do not change.
- Add `CardJob` (`{"step", "started"}`) and the two fields `deploy` and `checks` to `BoardCard` in `flai/internal/workitem/boardview.go`, beside `Rebase` and `CloseOut`, each omitted when empty.
- Fill them in `boardRebase` (`flai/internal/hostapi/board_rebase.go`) with a helper beside `cardCloseOut`, for cards in states of the active or waiting kind: `deploy` from `kluster.Running(root)` when its kind is `deploy` and its namespace is the story's, its step the record step whose outcome is `running`; `checks` from the story's live checks state, its step the state's `current`. Read the kluster job once per `board.get`, not once per card.
- When `board.get`'s stages are listed in `flai/internal/hostapi/timing_test.go`, add the new stage there.
- Test in `flai/internal/hostapi/board_rebase_test.go`: a card whose story has a running deploy, one with a live checks run, one with both, one with a checks state that says running for a dead PID (no field), and one with neither; the JSON shape in `flai/internal/workitem/boardview_test.go`; and the package's read in `flai/internal/checksstate/checksstate_test.go`.

## Done when

- `board.get` gives a story's card `deploy` and `checks`, each with its step and start, and neither when none runs, and the tests show each case.

## Notes

Pattern to copy: `cardCloseOut` in `flai/internal/hostapi/board_rebase.go`. The package move was found while writing ADR-0357 (its Consequences).
