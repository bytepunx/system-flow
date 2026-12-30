---
id: T-4467
type: task
nature: improvement
title: A board card holds its parent epic, hold line, asked line, and share line as links beside the card's own link
status: done
parent: S-1052
owner: alex
created: 2026-12-23T05:55:51Z
updated: 2026-12-30T10:36:53Z
transitions:
  - to: ready
    at: 2026-12-30T09:49:01Z
    by: agent-S-1052
  - to: in-progress
    at: 2026-12-30T09:49:02Z
    by: agent-S-1052
  - to: done
    at: 2026-12-30T10:36:53Z
    by: agent-S-1052
stream: S-1052
tags: [dashboard]
touches: [flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, design/components/flaiover/src/lib/components/BoardCard.examples.json, flaiover/src/lib/activity.ts, flaiover/src/lib/activity.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, flaiover/src/routes/board/cardmenu.svelte.test.ts, flaiover/e2e/board-layout.e2e.ts]
usage:
  source: log
  seconds: 2871
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1154
      output: 123418
      cache_read: 21842332
      cache_write: 492345
      cost: 9.9368
    - model: claude-sonnet-5-6
      input: 58
      output: 31689
      cache_read: 2183299
      cache_write: 415070
      cost: 1.573
  strategic:
    - kind: orchestrator
      seconds: 10
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 4
          output: 21
          cache_read: 159169
          cache_write: 18703
          cost: 0.2243
---
# T-4467 A board card holds its parent epic, hold line, asked line, and share line as links beside the card's own link

## Work

Criteria 1, 2, and 7 for the card. It waits for nothing in this story; the story waits for S-1048's `IdLink`.

- The card stops being one `<a>`. Its title or ID carries the card's link, stretched over the face with an overlay, and the parent epic and the hold line's stories sit above the overlay as links of their own. Keyboard order: the card's link, then each inner link.
- The agent dots and each details line with a tooltip keep it on hover, `BLOCKED` with its reason (S-1067) included, and a click on one still opens the item.
- `holdLine`, `askedLine`, and `shareLine` in `lib/activity.ts` return the IDs they name beside their words, so the card draws each with `IdLink`.
- The card's own `<a>` keeps `data-id` and its key handler, so the board page's `a[data-id]` selectors stand. `draggable` and the drag handlers move to the card's outer element, and every link on the card has `draggable="false"`, so a drag from anywhere on the card moves it, with the whole card as its image. Tests that look for a details line inside `a[data-id]` look in the card instead.
- Keep the card's drag on the board working: check the board's drag test and the card menu's.

## Done when

- The card test finds the card's link, the parent's link, and a hold line story's link, and no `<a>` inside another `<a>`. It also covers a card with no parent and no hold, which has one link.
- Unit tests cover the three lines' IDs.
- A case in `flaiover/e2e/board-layout.e2e.ts` finds that a click on the card's title and on a line with a tooltip opens the item, that a click on the parent opens the parent, and that Tab reaches the card's link and then the parent's. It passes with `scripts/flaiover-e2e.sh board-layout.e2e.ts`, which no tier runs.
- `flai test` on the changed paths passes, `components.examples` included.

## Notes

Drafted by planner-E-0044. S-1067, in progress on 2026-12-29, adds a line to the card, `Awaiting you on TH-nnnn`, as a link of its own outside the card's `<a>`. Keep it above the overlay, in the keyboard order.

Changed by planner-S-1052 on 2026-12-29, as approved on TH-1734: the tooltips, the drag on the card's outer element, which replaces the line settled on TH-1599, the browser case, and the card with one link.
