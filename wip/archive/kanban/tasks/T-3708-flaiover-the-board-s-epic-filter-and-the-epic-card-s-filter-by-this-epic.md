---
id: T-3708
type: task
nature: improvement
title: "flaiover: the board's epic filter and the epic card's Filter by this epic"
status: done
parent: S-0869
owner: alex
created: 2026-12-04T18:46:25Z
updated: 2026-12-04T19:04:27Z
transitions:
  - to: ready
    at: 2026-12-04T18:46:26Z
    by: agent-S-0869
  - to: in-progress
    at: 2026-12-04T18:46:28Z
    by: agent-S-0869
  - to: done
    at: 2026-12-04T19:04:27Z
    by: agent-S-0869
stream: S-0869
tags: []
touches: [flaiover/src/lib/server/board.ts, flaiover/src/lib/boardepic.svelte.ts, flaiover/src/lib/boardepic.svelte.test.ts, flaiover/src/lib/components/EpicFilter.svelte, flaiover/src/lib/components/CardMenu.svelte, flaiover/src/lib/cardmenu.ts, flaiover/src/lib/cardmenu.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, flaiover/src/routes/board/cardmenu.svelte.test.ts, design/system/flaiover-dashboard.md]
usage:
  source: log
  seconds: 1079
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 63
      output: 17122
      cache_read: 4659123
      cache_write: 187191
      cost: 2.4469
---
# T-3708 flaiover: the board's epic filter and the epic card's Filter by this epic

## Work

- `board.ts` passes on each card's `epic` from `board.get` (the other task of this layer adds it: a story's parent epic, a task's story's epic, absent on an epic).
- `$lib/boardepic.svelte.ts`: the epic filter, none by default, kept per browser in `localStorage` like `boardnatures.svelte.ts`; the options are the board's epic cards that are open (`isOpen` on the flow), not archived, and not cancelled, by ID; a kept epic no longer among them reads as none. A card shows under the filter when it is the epic or its `epic` is it.
- `EpicFilter.svelte`: a labelled select beside the legend, `None` first, then each option as `E-nnnn title`; choosing `None` clears it.
- The board's `cards()` applies the filter with the type and nature toggles; counts and WIP stay the whole lane's, as the toggles leave them.
- `cardMenu` gives an open, unarchived epic card a `filter` entry, `Filter by this epic`, or `Clear epic filter` when it is the filter already; picking it sets the filter, which the select shows.
- Tests for the module, the menu entry, and the board page; document it in `design/system/flaiover-dashboard.md`'s `/board` row.
- Waits for nothing: it reads the `epic` field by the contract above and touches no path of the flai task.

## Done when

- Choosing an epic hides every story and task not of it; `None` shows all again; only open, unarchived epics are offered; the epic card's menu sets the filter and the select shows it.
- `flai test` on the changed paths passes.

## Notes
