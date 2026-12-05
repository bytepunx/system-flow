---
id: S-0873
type: story
nature: improvement
title: Show the card ID at the top of the right click menu that spawned it
status: done
owner: alex
created: 2026-12-05T20:12:55Z
updated: 2026-12-05T20:32:30Z
transitions:
  - to: ready
    at: 2026-12-05T20:12:57Z
    by: alex
  - to: in-progress
    at: 2026-12-05T20:13:28Z
    by: agent-S-0873
  - to: review
    at: 2026-12-05T20:25:34Z
    by: agent-S-0873
  - to: done
    at: 2026-12-05T20:32:30Z
    by: alex
tags: [dashboard]
touches: [flaiover/src, flaiover/src/lib/components/CardMenu.svelte, flaiover/src/routes/board/cardmenu.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 734
  priced_by: harness
  turns:
    - day: 2026-12-05
      ceremony: 1
      work: 44
  models:
    - model: claude-opus-5-5
      input: 100
      output: 13955
      cache_read: 9560592
      cache_write: 238350
      cost: 4.0984
  strategic:
    - kind: planner
      seconds: 1167
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 46
          output: 142
          cache_read: 1992758
          cache_write: 141141
          cost: 0.146
        - model: claude-opus-5-5
          input: 276
          output: 19517
          cache_read: 23309723
          cache_write: 314550
          cost: 7.0275
    - kind: orchestrator
      seconds: 82
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 30
          output: 206
          cache_read: 903867
          cache_write: 174864
          cost: 0.3534
        - model: claude-sonnet-5-5
          input: 4
          output: 32
          cache_read: 14036
          cache_write: 16405
          cost: 0.0253
forecast:
  duration: 35m
  delivery: 2026-12-05T20:50:00Z
  basis: "flai forecast gave 2m from size 2 (1 criterion, 1 folder touch); raised to 35m for one task over four files plus a close-out of about 7m, as S-0869's like-sized board-menu change took about 35m."
  by: planner-S-0873
  at: 2026-12-05T20:15:08Z
---
# S-0873 Show the card ID at the top of the right click menu that spawned it

## Goal

The right-click menu can be 'spawned' from a right click on a card that can shift underneath it if the board has a temporary notification that appears. To remedy this, lets put the owning card's ID at the top of the menu so that it's clear which card the menu is related to.

## Acceptance criteria
- [x] All right-click menus spawned from a card show it's ID at the top (i.e. `S-0001` or `E-0212`)

## Tasks
- T-3719 The card's menu shows the card's ID at its top

## Notes

### Planning

The board's card menu is the only menu spawned from a card. `CardMenu.svelte` builds it on `Menu.svelte`, which the lane menu shares. A right click, the context-menu key, the `⋯` button, and a long press all open that one component, so one change covers every way in. No other page opens a menu from a card.

The story's agent started the story at 20:13 and wrote T-3719 before this plan landed. Its touches match the files predicted here, so the plan keeps it as the story's one task and adds none.

Touches, and where each came from:

| Touch | Source | Why |
|-------|--------|-----|
| `flaiover/src` | declared | The operator's touch, kept. It is a folder: the story's claim narrows it to the task's files (ADR-0096). |
| `flaiover/src/lib/components/CardMenu.svelte` | layout | Puts the card's ID at the top of the menu it builds on `Menu.svelte`. |
| `flaiover/src/routes/board/cardmenu.svelte.test.ts` | layout | Tests the ID at the top of the card's menu. |
| `design/system/flaiover-dashboard.md` | co-change, design | 19% of `flaiover/src` commits change it. Its `/board` row describes the card's menu. |
| `docs/users/flaiover.md` | co-change | 15% of `flaiover/src` commits change it. **The card menu** says what the menu lists. |

If the ID needs a title slot in `Menu.svelte` rather than a group heading, which `Menu.svelte` hides from screen readers, the task also changes `Menu.svelte` and its examples, `design/components/flaiover/src/lib/components/Menu.examples.json`, and `flai task done` widens the touches.

`flai touches suggest` also lists flai's host API and serve files. This story changes no data and no write, so they are left out.

Figures:

- Forecast 35m, delivery 2026-12-05T20:50:00Z. `flai forecast` gave 2m from size 2, one criterion and one folder touch. I raised it: the task changes four files, and the close-out takes about 7m alone. S-0869, a board-menu change of like size, took about 35m. Delivery counts from the story's start at 20:13.
- Cost of delay: none yet. The story has no inputs and no epic, so `flai cod` cannot work out a value. The inputs are the operator's, asked for on the plan's thread.

No `after`: the story reads nothing another open story writes.
