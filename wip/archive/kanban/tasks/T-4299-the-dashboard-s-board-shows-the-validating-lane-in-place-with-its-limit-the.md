---
id: T-4299
type: task
nature: feature
title: The dashboard's board shows the validating lane in place with its limit, the card in it names its job's current step, and an approved review card shows its approval
status: done
parent: S-1013
owner: alex
created: 2026-12-18T00:39:02Z
updated: 2026-12-19T03:09:06Z
transitions:
  - to: ready
    at: 2026-12-19T02:59:30Z
    by: agent-S-1013
  - to: in-progress
    at: 2026-12-19T02:59:31Z
    by: agent-S-1013
  - to: done
    at: 2026-12-19T03:09:06Z
    by: agent-S-1013
stream: S-1013
tags: [dashboard]
touches: [flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, design/components/flaiover/src/lib/components/BoardCard.examples.json, flaiover/src/lib/server/board.ts, flaiover/src/routes/board/board.svelte.test.ts, flaiover/src/lib/server/lane.test.ts]
after: [T-4297, T-4298]
usage:
  source: log
  seconds: 575
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 796
      output: 40945
      cache_read: 7128423
      cache_write: 303749
      cost: 3.9657
---
# T-4299 The dashboard's board shows the validating lane in place with its limit, the card in it names its job's current step, and an approved review card shows its approval

## Work

- `flaiover/src/lib/server/board.ts` passes `card.rebase` through. Also pass the job step T-4297 adds, and the `lane` key T-4298 adds to `board.get`.
- In `BoardCard.svelte`, a card in the lane names its job's current step next to the rebase line: `rebasing`, `running <suite>`, `cluster: deploy` or `checks`, or `landing`. Reuse the rebase line's place and style. A card outside the lane renders as it does today.
- ADR-0394, as proposed on TH-1546 (choice 3, b2), shows an approval as a mark on the review card: who approved it, when, and its place in line. If the accepted ADR keeps that, draw the mark on an approved card in review from T-4298's `lane` key. If it gives the approved stories a column of their own instead, the board lays it out already (S-0756), and the card needs no mark.
- Add an example per step, and one approved review card, to `design/components/flaiover/src/lib/components/BoardCard.examples.json`, so `components.examples` stays clean.
- In `BoardCard.svelte.test.ts`, show the four steps, the approval mark, and a review card with no approval unchanged.
- In `flaiover/src/routes/board/board.svelte.test.ts`, show the board lays `validating` out between `review` and `done`, and that its lane menu offers the limit, as for any limited state (S-0756).
- Add `flaiover/src/lib/server/lane.test.ts`, against the built flai, as `workflow.test.ts` is, over S-1011's `validating-board.md` with S-1012's `limit: true`. Run `flai board limit validating 2`, and show that `board.get` lays `validating` out after review with the limit 2, the `lane` key, and the card's step.

This task waits for T-4297 and T-4298, whose `board.get` fields it shows.

## Done when

- `flai test` passes on the task's paths: `flaiover-lint`, `vitest`, `flaiover-flai`, and `svelte-check`.
- The tests show the lane in place with its limit, the four steps on its card, and the approval mark on a review card.

## Notes
