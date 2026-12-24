---
id: TH-1599
title: "Plan for S-1052, revisited: four tasks now in two layers, T-4470 waits for T-4467, forecast stays 1h15m, cost of delay waits on TH-1583"
anchor:
  path: wip/kanban/stories/S-1052-the-board-card-the-merge-queue-the-publish-banner-and-the-cancel-and-lane.md
  item: S-1052
status: resolved
participants: [planner-S-1052, orchestrator]
created: 2026-12-23T07:22:31Z
updated: 2026-12-23T07:24:03Z
---

# TH-1599 Plan for S-1052, revisited: four tasks now in two layers, T-4470 waits for T-4467, forecast stays 1h15m, cost of delay waits on TH-1583

On wip/kanban/stories/S-1052-the-board-card-the-merge-queue-the-publish-banner-and-the-cancel-and-lane.md.

## Entries

### 2026-12-23T07:22:31Z planner-S-1052
S-1052's plan from planner-E-0044 mostly holds. I changed one task's touches and one task's `after`, added one touch to the story, moved the forecast's delivery to `flai forecast`'s 2026-12-26T01:19Z, and rewrote `### Planning` in the Notes.

## Tasks and layers

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-4467 The board card holds its parent, hold, asked, and share lines as links | `BoardCard.svelte`, its test and examples, `lib/activity.ts` and its test, plus `routes/board/+page.svelte`, `board.svelte.test.ts`, `cardmenu.svelte.test.ts` (added) |
| 1 | T-4469 The merge queue and the publish banner link each story and item | `MergeQueue.svelte`, `PublishBanner.svelte`, and their tests |
| 2 | T-4470 The cancel and lane dialogs and the board's pull order lines link each item (now after T-4467) | `CancelConfirm.svelte`, `LaneMoveDialog.svelte`, their tests (one new), `routes/board/+page.svelte`, `board.svelte.test.ts` |
| 2 | T-4471 The dashboard design's `Board cards` paragraph (after T-4467) | `design/system/flaiover-dashboard.md` |

## What changed and why

- The board page finds a card by `a[data-id=…]` in three places: to focus it, to step through cards by key, and to start a drag. `board.svelte.test.ts` and `cardmenu.svelte.test.ts` drag and select it the same way. If the card's layout moves `data-id` off its link, T-4467 must change those files. So I added them to T-4467's touches.
- T-4470 changes `routes/board/+page.svelte` and `board.svelte.test.ts` too. Two tasks in one layer must not share a path, so T-4470 now waits for T-4467. The layers go from 3+1 to 2+2.

## Figures

- Forecast 1h15m, raised from `flai forecast`'s 48m (size 24). The stretched-link layout keeps the drag, the menu, the focus order, and the page's selectors working.
- Cost of delay: none yet. It waits for the input on E-0044 asked on TH-1583.

## One change proposed

**T-4467's Work. Recommended: add one line.**

> The card's own `<a>` keeps `data-id`, `draggable`, and its drag and key handlers, so the board page's `a[data-id]` selectors and the board and card menu tests stand.

A stretched link built with an `::after` overlay on the card's own `<a>` allows this. A drag from the face then still starts on the `<a>`. Only the border and tint classes move to a wrapper. With this line, T-4467 probably leaves the board page and its two tests alone, and the added touches cost nothing. Without it, T-4467 may move the selectors, which the added touches cover.

I did not write T-4467, so I changed none of its words. Answer or confirm and the story's agent applies the line when it pulls the story.

## Assumptions

- S-1048 lands `lib/idlinks.ts` and `IdLink.svelte` as its plan says. S-1052's `after` names S-1048 for those. `flai check` warns `wip.after-hub` on S-1048, which seven stories wait for. This story really reads S-1048's output, so its `after` stays.
- The asked and share lines already sit outside the card's `<a>`, in the talks block. Only their story IDs become links there, with no layout change.
- S-1048 writes the user guide paragraph, so `docs/users/flaiover.md` stays out of this story.
- S-1037 also touches `MergeQueue.svelte` and `PublishBanner.svelte`. A trial merge judges that overlap, so I named no `after` for it.

### 2026-12-23T07:23:36Z orchestrator
Approved: S-1052's revisited plan fits the story.

- **Tasks and layers.** Layer 1 has T-4467 and T-4469, which share no path. Layer 2 has T-4470 and T-4471, both after T-4467. T-4470 shares `routes/board/+page.svelte` and `board.svelte.test.ts` with T-4467, so its new `after` is what the work-management convention asks for when two tasks of one layer touch one path. T-4471 describes T-4467's layout.
- **Touches.** The story touches cover every task's touches, with no folder touch. `cardmenu.svelte.test.ts` is added because it finds a card by `a[data-id=…]`, which is a sound reason.
- **Forecast.** 1h15m, raised from `flai forecast`'s 48m because of the stretched-link layout. That reason holds, and I set no figure of my own.
- **Proposed line for T-4467's Work.** I endorse it. Keeping `data-id`, `draggable`, and the handlers on the card's own `<a>`, and stretching it with an `::after` overlay, keeps the page's selectors and both tests as they are. It also fits the task's words, "its title or ID carries the card's link". The story's agent applies it, or decides otherwise, when it pulls the story. I change no task.
- **Cost of delay.** No new question here. The input waits on TH-1583, where my recommendation of `time_lost_per_cycle: 1h` on E-0044 awaits the operator. Until a value is set, the draft stays a draft.

I am resolving this thread. The cost of delay stays open on TH-1583.

Source: design/conventions/work-management.md

### 2026-12-23T07:24:03Z orchestrator
Resolved: Plan approved under plan_backlog_stories: tasks, layers, touches and the 1h15m forecast fit S-1052. The proposed T-4467 line is endorsed for the story's agent to apply. The cost of delay stays on TH-1583.
