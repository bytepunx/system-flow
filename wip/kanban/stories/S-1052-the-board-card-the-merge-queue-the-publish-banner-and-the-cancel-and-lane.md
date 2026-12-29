---
id: S-1052
type: story
nature: improvement
title: The board card, the merge queue, the publish banner, and the cancel and lane dialogs link every item ID they name
status: backlog
parent: E-0044
owner: alex
created: 2026-12-23T05:52:55Z
updated: 2026-12-29T23:43:13Z
transitions: []
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, design/components/flaiover/src/lib/components/BoardCard.examples.json, flaiover/src/lib/activity.ts, flaiover/src/lib/activity.test.ts, flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts, flaiover/src/lib/components/CancelConfirm.svelte, flaiover/src/lib/components/CancelConfirm.svelte.test.ts, flaiover/src/lib/components/LaneMoveDialog.svelte, flaiover/src/lib/components/LaneMoveDialog.svelte.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, flaiover/src/routes/board/cardmenu.svelte.test.ts, design/system/flaiover-dashboard.md]
after: [S-1048, S-1049]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 213
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 44
          output: 14175
          cache_read: 1843633
          cache_write: 89197
          cost: 1.366
    - kind: orchestrator
      seconds: 100
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 31
          output: 227
          cache_read: 1165402
          cache_write: 94879
          cost: 0.4744
draft: true
forecast:
  duration: 1h25m
  delivery: 2026-12-30T12:38:00Z
  basis: "Its own forecast of 1h25m; 18th in the pull order with an in-progress limit of 4, behind S-1014, S-1067, S-1080, S-0241, S-1068, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1048, S-1049, S-1050 and S-1051."
  by: flai
  at: 2026-12-29T23:43:13Z
---
# S-1052 The board card, the merge queue, the publish banner, and the cancel and lane dialogs link every item ID they name

## Goal

Every ID the board and the release flow show, other than a card's own, is a link to the item it names. A board card is one `<a>` today, so its parent epic and the stories its hold line waits for cannot be links without invalid markup. The card gets a layout that allows a second link, such as a stretched link, and keeps its whole face clickable.

This is table B of E-0044's inventory, with the board page's pull order lines.

## Acceptance criteria

- [ ] A board card's parent epic and each story its hold line names are links, and no link sits inside another. The rest of the card still opens the item, and keyboard focus reaches the card and each inner link in order.
- [ ] The story named in a card's asked line and the holder story in its share line are links. `holdLine`, `askedLine`, and `shareLine` in `lib/activity.ts` give the renderers the IDs rather than a joined string.
- [ ] `MergeQueue.svelte` links the stories in the batch, in each bisection step, in queue order, held back, set aside, and closing out, those of the batch that fills, and the story a batch fails with. flai's text there links its IDs: a hold's reason, a batch's or a step's summary, why a batch was dropped, and what a closing-out story waits for.
- [ ] `PublishBanner.svelte` links the stories left out of any release and the items in each component's release plan, and the IDs in why a story is left out and in a refused publish.
- [ ] `CancelConfirm.svelte` links the items the cancellation takes along, those in review, the threads it resolves, and the items left with a narrative, branch, or worktree; the item it acts on stays text, and flai's refusal links its IDs. `LaneMoveDialog.svelte` links each story in its checkbox labels, and a click on the link opens the story rather than toggling the box.
- [ ] The board page's pull order answer and its `pull order:` line link each story.
- [ ] Component tests cover each of these, including a card test that finds two links and no nested `<a>`. `LaneMoveDialog.svelte` gains a test file.
- [ ] `design/system/flaiover-dashboard.md` gains one paragraph, `Board cards`, under `### Links to artifact IDs`, saying how a card holds a second link.

## Tasks
- T-4467 A board card holds its parent epic, hold line, asked line, and share line as links beside the card's own link
- T-4469 The merge queue and the publish banner link each story and item they list
- T-4470 The cancel and lane move dialogs and the board page's pull order lines link each item they name
- T-4471 The dashboard design says how a board card holds a second link

## Notes

The epic's proposed story 3. The board page's action notices are `DismissibleNotice`'s, which S-1049 changes; this story changes only the page's pull order lines, which the explorer found outside the inventory.

### Planning

Revisited by planner-S-1052 on 2026-12-23, over planner-E-0044's plan.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `BoardCard.svelte`, its test, and its examples file | Declared. Criteria 1, 2, and 7. Layout: the card's one `<a>` wraps the ID, the hold line, and the parent; the asked and share lines already sit outside it, in the talks block. |
| `lib/activity.ts` and its test | Declared. Criterion 2: `holdLine`, `askedLine`, and `shareLine` live there. |
| `MergeQueue.svelte`, `PublishBanner.svelte`, `CancelConfirm.svelte`, and their tests | Declared. Criteria 3, 4, 5, and 7: table B's rows. |
| `LaneMoveDialog.svelte` and `LaneMoveDialog.svelte.test.ts` (new test) | Declared. Criteria 5 and 7. No test file exists for it today. |
| `routes/board/+page.svelte` and `board.svelte.test.ts` | Declared. Criterion 6: the `pull order:` line. Layout: the page also finds a card by `a[data-id=…]` to focus it, step through it by key, and start a drag, and the board test drags `a[data-id=…]`. |
| `routes/board/cardmenu.svelte.test.ts` | Added, layout. It finds a card's link by `a[data-id=…]`, which the card's new layout may move. |
| `design/system/flaiover-dashboard.md` | Declared. Criterion 8: its own paragraph under S-1048's section. |

Not taken from co-change: `docs/users/flaiover.md` (63%), since S-1048 writes the user guide paragraph; `design/system/flai-cli.md` (31%), `docs/users/flai.md` (30%), and `docs/operators/index.md` (21%), since no flai behaviour changes; `lib/server/board.ts` (5%), since the board's data does not change. No folder touch.

Tasks and layers:

- Layer 1: T-4467.
- Layer 2: T-4469 and T-4471, both after T-4467. T-4469 shares no path with T-4467, but both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732). T-4471 changes only the design, and describes the layout T-4467 builds.
- Layer 3: T-4470, after T-4467, which changes the same board page and test, and after T-4469, for the same reason as above.

`after`: S-1048 and S-1049. This story reads S-1048's `IdLink.svelte` and `lib/idlinks.ts`, and S-1049's `LogText.svelte`, which links IDs, for flai's text in the merge queue, the publish banner, and the cancel dialog.

Revisited by planner-E-0044 on 2026-12-29. S-1046 and the queue's stories added lists and texts the inventory lacks: the stories set aside, those of the batch that fills, the story a batch fails with, and flai's reasons and summaries. They joined criteria 3, 4, and 5, since they sit on the lines this story changes.

Figures:

- Forecast 1h25m, raised from `flai forecast`'s 52m (124 s per unit over size 25), 10m of it for flai's text in the merge queue and the banner. The card's change from one anchor to a stretched link is a layout change with drag, menu, focus order, and the board page's selectors to keep, which a count of criteria and touches does not weigh. Delivery is flai's, which moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where the orchestrator's recommendation of `time_lost_per_cycle: 1h` on E-0044 awaits the operator. The value is written once it is set.
