---
id: S-0873
type: story
nature: improvement
title: Show the card ID at the top of the right click menu that spawned it
status: in-progress
owner: alex
created: 2026-12-05T20:12:55Z
updated: 2026-12-05T20:14:48Z
transitions:
  - to: ready
    at: 2026-12-05T20:12:57Z
    by: alex
  - to: in-progress
    at: 2026-12-05T20:13:28Z
    by: agent-S-0873
tags: [dashboard]
touches: [flaiover/src, flaiover/src/lib/components/Menu.svelte, flaiover/src/lib/components/CardMenu.svelte, flaiover/src/routes/board/cardmenu.svelte.test.ts, design/components/flaiover/src/lib/components/Menu.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
forecast:
  duration: 45m
  delivery: 2026-12-05T21:00:00Z
  basis: "flai forecast gave 2m from size 2 (1 criterion, 1 folder touch); raised to 45m for two tasks over seven files and a close-out of about 7m, as S-0869's like-sized board-menu change took about 35m."
  by: planner-S-0873
  at: 2026-12-05T20:14:46Z
---
# S-0873 Show the card ID at the top of the right click menu that spawned it

## Goal

The right-click menu can be 'spawned' from a right click on a card that can shift underneath it if the board has a temporary notification that appears. To remedy this, lets put the owning card's ID at the top of the menu so that it's clear which card the menu is related to.

## Acceptance criteria
- [ ] All right-click menus spawned from a card show it's ID at the top (i.e. `S-0001` or `E-0212`)

## Tasks
- T-3719 The card's menu shows the card's ID at its top

## Notes

### Planning

The board's card menu is the only menu spawned from a card. `CardMenu.svelte` builds it on `Menu.svelte`, which the lane menu shares. A right click, the context-menu key, the `⋯` button, and a long press all open that one component, so one change covers every way in. No other page opens a menu from a card.

Touches, and where each came from:

| Touch | Source | Why |
|-------|--------|-----|
| `flaiover/src` | declared | The operator's touch, kept. It is a folder: the story's claim narrows it to the tasks' files (ADR-0096). |
| `flaiover/src/lib/components/Menu.svelte` | layout | Gains an optional title drawn above the first group, outside the menu items, so the arrow keys skip it. |
| `flaiover/src/lib/components/CardMenu.svelte` | layout | Passes the card's ID as that title. |
| `flaiover/src/routes/board/cardmenu.svelte.test.ts` | layout | Tests the ID at the top of the card's menu. |
| `design/components/flaiover/src/lib/components/Menu.examples.json` | layout | `flai check` keeps a component's examples in step with its props (`components.examples`). |
| `design/system/flaiover-dashboard.md` | co-change, design | 19% of `flaiover/src` commits change it. Its `/board` row describes the card's menu. |
| `docs/users/flaiover.md` | co-change | 15% of `flaiover/src` commits change it. **The card menu** says what the menu lists. |

`flai touches suggest` also lists flai's host API and serve files. This story changes no data and no write, so they are left out.

Figures:

- Forecast 45m, delivery 2026-12-05T21:00:00Z. `flai forecast` gave 2m from size 2, one criterion and one folder touch. I raised it: the plan has two tasks over seven files, and the close-out takes about 7m alone. S-0869, a board-menu change of like size, took about 35m. Delivery counts from the story's start at 20:13.
- Cost of delay: none yet. The story has no inputs and no epic, so `flai cod` cannot work out a value. The inputs are the operator's, asked for on the plan's thread.

No `after`: the story reads nothing another open story writes.
