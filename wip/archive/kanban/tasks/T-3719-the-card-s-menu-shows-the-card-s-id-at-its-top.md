---
id: T-3719
type: task
nature: improvement
title: The card's menu shows the card's ID at its top
status: done
parent: S-0873
owner: alex
created: 2026-12-05T20:14:48Z
updated: 2026-12-05T20:19:09Z
transitions:
  - to: ready
    at: 2026-12-05T20:14:56Z
    by: agent-S-0873
  - to: in-progress
    at: 2026-12-05T20:14:56Z
    by: agent-S-0873
  - to: done
    at: 2026-12-05T20:19:09Z
    by: agent-S-0873
stream: S-0873
tags: []
touches: [flaiover/src/lib/components/CardMenu.svelte, flaiover/src/routes/board/cardmenu.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flaiover/src/routes/board/lanemenu.svelte.test.ts]
usage:
  source: log
  seconds: 253
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 30
      output: 4218
      cache_read: 2889499
      cache_write: 72037
      cost: 1.2387
---
# T-3719 The card's menu shows the card's ID at its top

## Work

`CardMenu.svelte` heads the menu's first group, the card's own entries, with the card's ID, as `Menu.svelte` already heads the lane group with the lane's name. `CardMenu` is the only menu a card spawns (the lane menu opens from a lane's empty space), so this covers every right-click menu from a card, whichever way it opens: right click, long press, the context-menu key, or the `⋯` button. The test in `cardmenu.svelte.test.ts` checks the heading's text and that it comes first. The `/board` row of `design/system/flaiover-dashboard.md` and the card menu paragraph of `docs/users/flaiover.md` say so. Waits for nothing: it is the story's only task.

## Done when

- A card's menu shows the card's ID, such as `S-0001` or `E-0212`, as the first line, above its entries.
- `cardmenu.svelte.test.ts` checks it, and `flai test` on the changed paths passes.
- The design and the user guide say the menu is headed by the card's ID.

## Notes
