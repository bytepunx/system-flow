---
id: T-3906
type: task
nature: feature
title: board.get's story card carries the story's running kluster job and checks run, with a test
status: backlog
parent: S-0921
owner: alex
created: 2026-12-09T17:21:40Z
updated: 2026-12-09T17:21:40Z
transitions: []
stream: S-0921
tags: [flai, hostapi]
touches: [flai/internal/workitem/boardview.go, flai/internal/workitem/boardview_test.go, flai/internal/hostapi/board_rebase.go, flai/internal/hostapi/board_rebase_test.go, flai/internal/hostapi/timing_test.go]
after: [T-3905]
---
# T-3906 board.get's story card carries the story's running kluster job and checks run, with a test

## Work

Build the card field T-3905's ADR names; it waits for T-3905 because the field's name and shape are that ADR's.

- Add the field to `BoardCard` in `flai/internal/workitem/boardview.go`, beside `Rebase` and `CloseOut`, omitted when empty.
- Fill it in `boardRebase` (`flai/internal/hostapi/board_rebase.go`) with a helper beside `cardCloseOut`: the kluster job from `kluster.Running(root)` when its namespace is the story's, and the checks run from the story's state under `.flai-cache/checks` (`serve.ChecksOf(root)`) while it runs. Read each once per `board.get`, not once per card.
- When `board.get`'s stages are listed in `flai/internal/hostapi/timing_test.go`, add the new stage there.
- Test in `flai/internal/hostapi/board_rebase_test.go`: a card whose story has a running deploy, one with a running checks run, one with both, and one with neither; and the JSON shape in `flai/internal/workitem/boardview_test.go`.

## Done when

- `board.get` gives a story's card the kind, id, step, and start of its running deploy or checks run, and no field when none runs, and the tests show each case.

## Notes

Pattern to copy: `cardCloseOut` in `flai/internal/hostapi/board_rebase.go`.
