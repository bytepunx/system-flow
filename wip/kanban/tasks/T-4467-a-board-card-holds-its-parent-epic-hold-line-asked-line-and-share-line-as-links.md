---
id: T-4467
type: task
nature: improvement
title: A board card holds its parent epic, hold line, asked line, and share line as links beside the card's own link
status: backlog
parent: S-1052
owner: alex
created: 2026-12-23T05:55:51Z
updated: 2026-12-29T22:01:21Z
transitions: []
stream: S-1052
tags: [dashboard]
touches: [flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, design/components/flaiover/src/lib/components/BoardCard.examples.json, flaiover/src/lib/activity.ts, flaiover/src/lib/activity.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, flaiover/src/routes/board/cardmenu.svelte.test.ts]
---
# T-4467 A board card holds its parent epic, hold line, asked line, and share line as links beside the card's own link

## Work

Criteria 1, 2, and 7 for the card. It waits for nothing in this story; the story waits for S-1048's `IdLink`.

- The card stops being one `<a>`. Its title or ID carries the card's link, stretched over the face with an overlay, and the parent epic and the hold line's stories sit above the overlay as links of their own. Keyboard order: the card's link, then each inner link.
- `holdLine`, `askedLine`, and `shareLine` in `lib/activity.ts` return the IDs they name beside their words, so the card draws each with `IdLink`.
- The card's own `<a>` keeps `data-id`, `draggable`, and its drag and key handlers, so the board page's `a[data-id]` selectors and the board and card menu tests stand (TH-1599).
- Keep the card's drag on the board working: check the board's drag test and the card menu's.

## Done when

- The card test finds the card's link, the parent's link, and a hold line story's link, and no `<a>` inside another `<a>`.
- Unit tests cover the three lines' IDs.
- `flai test` on the changed paths passes, `components.examples` included.

## Notes

Drafted by planner-E-0044. S-1067, in progress on 2026-12-29, adds a line to the card, `Awaiting you on TH-nnnn`, as a link of its own outside the card's `<a>`. Keep it above the overlay, in the keyboard order.
