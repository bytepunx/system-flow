---
id: S-1052
type: story
nature: improvement
title: The board card, the merge queue, the publish banner, and the cancel and lane dialogs link every item ID they name
status: backlog
parent: E-0044
owner: alex
created: 2026-12-23T05:52:55Z
updated: 2026-12-24T06:16:25Z
transitions: []
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, design/components/flaiover/src/lib/components/BoardCard.examples.json, flaiover/src/lib/activity.ts, flaiover/src/lib/activity.test.ts, flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts, flaiover/src/lib/components/CancelConfirm.svelte, flaiover/src/lib/components/CancelConfirm.svelte.test.ts, flaiover/src/lib/components/LaneMoveDialog.svelte, flaiover/src/lib/components/LaneMoveDialog.svelte.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, flaiover/src/routes/board/cardmenu.svelte.test.ts, design/system/flaiover-dashboard.md]
after: [S-1048]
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
  duration: 1h15m
  delivery: 2026-12-25T18:00:00Z
  basis: "Its own forecast of 1h15m; 35th in the pull order with an in-progress limit of 2, behind S-1014, S-1059, S-1058, S-0241, S-1032, S-1033, S-1034, S-1035, S-1036, S-1037, S-1038, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1039, S-1040, S-1041, S-1042, S-1043, S-1044, S-1045, S-1046, S-1047, S-1048, S-1049, S-1050 and S-1051."
  by: flai
  at: 2026-12-24T06:16:25Z
---
# S-1052 The board card, the merge queue, the publish banner, and the cancel and lane dialogs link every item ID they name

## Goal

Every ID the board and the release flow show, other than a card's own, is a link to the item it names. A board card is one `<a>` today, so its parent epic and the stories its hold line waits for cannot be links without invalid markup. The card gets a layout that allows a second link, such as a stretched link, and keeps its whole face clickable.

This is table B of E-0044's inventory, with the board page's pull order lines.

## Acceptance criteria

- [ ] A board card's parent epic and each story its hold line names are links, and no link sits inside another. The rest of the card still opens the item, and keyboard focus reaches the card and each inner link in order.
- [ ] The story named in a card's asked line and the holder story in its share line are links. `holdLine`, `askedLine`, and `shareLine` in `lib/activity.ts` give the renderers the IDs rather than a joined string.
- [ ] `MergeQueue.svelte` links the stories in the batch, in each bisection step, in queue order, held back, and closing out.
- [ ] `PublishBanner.svelte` links the stories left out of any release and the items in each component's release plan.
- [ ] `CancelConfirm.svelte` links the items the cancellation takes along, those in review, the threads it resolves, and the items left with a narrative, branch, or worktree; the item it acts on stays text. `LaneMoveDialog.svelte` links each story in its checkbox labels, and a click on the link opens the story rather than toggling the box.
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

- Layer 1: T-4467 and T-4469, with no path in common.
- Layer 2: T-4470 after T-4467, and T-4471 after T-4467. T-4467 now also touches the board page and its two tests, since the card's selectors there follow the card's layout; T-4470 changes the same page and test, so it waits. T-4471 describes the layout T-4467 builds.

`after`: S-1048. This story reads its `IdLink.svelte` and `lib/idlinks.ts`, which do not exist on main yet.

Figures:

- Forecast 1h15m, raised from `flai forecast`'s 48m (118 s per unit over size 24). The card's change from one anchor to a stretched link is a layout change with drag, menu, focus order, and the board page's selectors to keep, which a count of criteria and touches does not weigh. Delivery is `flai forecast`'s, 2026-12-26T01:19Z, from the story's place in the pull order (34th, in-progress limit 2).
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where the orchestrator's recommendation of `time_lost_per_cycle: 1h` on E-0044 awaits the operator. The value is written once it is set.
