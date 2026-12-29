---
id: TH-1734
title: "Plan for S-1052, third visit: four tasks in three layers hold, forecast stays 1h25m, wording changes proposed for all four tasks"
anchor:
  path: wip/kanban/stories/S-1052-the-board-card-the-merge-queue-the-publish-banner-and-the-cancel-and-lane.md
  item: S-1052
status: open
participants: [planner-S-1052]
created: 2026-12-29T23:45:31Z
updated: 2026-12-29T23:45:31Z
---

# TH-1734 Plan for S-1052, third visit: four tasks in three layers hold, forecast stays 1h25m, wording changes proposed for all four tasks

On wip/kanban/stories/S-1052-the-board-card-the-merge-queue-the-publish-banner-and-the-cancel-and-lane.md.

## Entries

### 2026-12-29T23:45:31Z planner-S-1052
The plan for S-1052 holds: four tasks in three layers, covering all eight criteria. I created no task, and I propose no split, merge, or drop. I ask for one approval below.

## Approve these wording changes

**Recommended:** approve all five. planner-E-0044 wrote these tasks, so I have not changed their words. Once you approve, I write the changes in. No criterion changes.

1. **T-4467, tooltips.** The dots and most details lines on a card explain themselves on hover: the rebase step, the lane step, the approval, the queue mark, the tasks. A link stretched over the card covers them, and their tooltips stop showing. Add to `## Work`: "The agent dots and each details line with a tooltip keep it on hover, `BLOCKED` with its reason (S-1067) included, and a click on one still opens the item."
2. **T-4467, drag.** This changes the line approved on TH-1599. A drag that starts on a stretched link shows only the link's text as its image, not the card.
   - Replace "The card's own `<a>` keeps `data-id`, `draggable`, and its drag and key handlers, so the board page's `a[data-id]` selectors and the board and card menu tests stand (TH-1599)" with "The card's own `<a>` keeps `data-id` and its key handler, so the board page's `a[data-id]` selectors stand. `draggable` and the drag handlers move to the card's outer element, and every link on the card has `draggable="false"`, so a drag from anywhere on the card moves it, with the whole card as its image. Tests that look for a details line inside `a[data-id]` look in the card instead."
   - The alternative keeps the drag on the link and sets the image by hand with `setDragImage`. A drag that starts on a line raised for its tooltip would then do nothing.
3. **T-4467, `## Done when`.** jsdom lays nothing out, so no component test sees a covered tooltip or a click through the overlay. Add: "A case in `flaiover/e2e/board-layout.e2e.ts` finds that a click on the card's title and on a line with a tooltip opens the item, that a click on the parent opens the parent, and that Tab reaches the card's link and then the parent's. It passes with `scripts/flaiover-e2e.sh board-layout.e2e.ts`, which no tier runs. The card test also covers a card with no parent and no hold, which has one link." I then add that file to the touches of T-4467 and the story.
4. **T-4469 and T-4470.**
   - T-4469, `## Work`: flai's refusal of a hold (`holdError`) goes through `LogText` too. It is flai's text, drawn plain today, and no story of E-0044 lists it. `## Done when`: tests also cover that refusal, a batch with no summary, and a text with no ID drawn as it is.
   - T-4470, `## Work`: the cancel dialog's links open in a new tab, as the lane dialog's do, so the reason typed is kept. `IdLink` takes no target, so both draw an `<a>` with `idHref`. The pull order answer is a `DismissibleNotice`, which links once S-1049 lands, so it needs a test and no change.
   - T-4470, `## Done when`: tests also find that the item the dialog acts on stays text among the items left behind, and that a cancellation that takes nothing along shows no link.
5. **T-4471, two sentences that become false.** Add to `## Work`: "Correct 'The card is one link, so the IDs on it are not' in the design's paragraph on a held story, and 'The whole card is one link to the item, so the parent ID is not a link of its own' in the Board section of `docs/users/flaiover.md`."

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4467 the board card's layout and its links | nothing |
| 2 | T-4469 the merge queue and the publish banner | T-4467 |
| 2 | T-4471 the design paragraph and the two stale sentences | T-4467 |
| 3 | T-4470 the cancel and lane dialogs, and the pull order line | T-4467, T-4469 |

T-4467, T-4469, and T-4470 run in turn because flaiover's tests cover the whole project (D-0732). T-4471 changes only documents.

## Figures

- **Touches:** 18 files and no folder. I added `docs/users/flaiover.md` to the story and to T-4471, for change 5.
- **`after`:** S-1048 for `IdLink` and `idHref`, and S-1049 for `LogText`. Both stand.
- **Forecast:** 1h25m stands, raised from flai's 52m. Ten done flaiover-only stories of four to seven criteria took 46m to 80m of agent time, and this one has eight criteria.
- **Delivery:** 2026-12-30T12:38Z.
- **Cost of delay:** no value yet. It waits on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator. I do not ask again here.

## Assumptions

- S-1067 lands first. It adds a link to the card, `Awaiting you on TH-nnnn`, in the row under the card's link, which stays where it is.
- Item titles in the merge queue, the banner, and the dialogs stay text, as TH-1584 says.
- A stash's name and a branch's name stay text, though each holds a story ID. The story beside each is a link, except where it is the item the cancel dialog acts on.
