---
id: T-3707
type: task
nature: improvement
title: "flai: board cards name their epic, and flai board --epic shows one epic's items"
status: done
parent: S-0869
owner: alex
created: 2026-12-04T18:46:19Z
updated: 2026-12-04T19:04:15Z
transitions:
  - to: ready
    at: 2026-12-04T18:46:26Z
    by: agent-S-0869
  - to: in-progress
    at: 2026-12-04T18:46:28Z
    by: agent-S-0869
  - to: done
    at: 2026-12-04T19:04:15Z
    by: agent-S-0869
stream: S-0869
tags: []
touches: [flai/internal/workitem/boardview.go, flai/internal/workitem/boardview_test.go, flai/cmd/board.go, flai/cmd/board_test.go, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, design/system/flai-cli.md]
usage:
  source: log
  seconds: 1067
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 43
      output: 11822
      cache_read: 3216965
      cache_write: 129249
      cost: 1.6895
---
# T-3707 flai: board cards name their epic, and flai board --epic shows one epic's items

## Work

- `workitem.BoardCard` gains the field `Epic`, JSON `epic`, omitted when empty: for a story its parent epic, for a task its story's parent epic (resolved from all items read, archived included), empty for an epic and for an item with none. `NewBoardView` fills it. Test it.
- `flai board --epic E-nnnn` keeps only the epic's own card and the cards whose `epic` is it, in the text and `--json` output; counts and WIP breaches stay the whole board's. Refuse an ID that is not an epic. Test it.
- Document the field and the flag: `docs/users/flai.md`, the regenerated `docs/users/flai-reference.md` (`make flai-reference` or its script), and `design/system/flai-cli.md` where `flai board` is described.
- Waits for nothing: the dashboard's task (the other task of this layer) reads the `epic` field by this contract and touches no path of this one.

## Done when

- `flai board --json` cards carry `epic` as above, and `flai board --epic` filters, each with a test that fails without it.
- `flai test` on the changed paths passes.

## Notes
