---
id: S-1052
type: story
nature: improvement
title: The board card, the merge queue, the publish banner, and the cancel and lane dialogs link every item ID they name
status: done
parent: E-0044
owner: alex
created: 2026-12-23T05:52:55Z
updated: 2026-12-30T11:47:05Z
transitions:
  - to: ready
    at: 2026-12-30T06:08:40Z
    by: alex
  - to: in-progress
    at: 2026-12-30T09:47:45Z
    by: agent-S-1052
  - to: review
    at: 2026-12-30T11:40:45Z
    by: agent-S-1052
  - to: validate
    at: 2026-12-30T11:45:12Z
    by: flai
  - to: done
    at: 2026-12-30T11:47:05Z
    by: orchestrator
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, design/components/flaiover/src/lib/components/BoardCard.examples.json, flaiover/src/lib/activity.ts, flaiover/src/lib/activity.test.ts, flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts, flaiover/src/lib/components/CancelConfirm.svelte, flaiover/src/lib/components/CancelConfirm.svelte.test.ts, flaiover/src/lib/components/LaneMoveDialog.svelte, flaiover/src/lib/components/LaneMoveDialog.svelte.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, flaiover/src/routes/board/cardmenu.svelte.test.ts, flaiover/e2e/board-layout.e2e.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [S-1048, S-1049]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 6794
  priced_by: harness
  turns:
    - day: 2026-12-30
      ceremony: 2
      work: 71
  subagents:
    - type: general-purpose
      runs: 4
      calls: 196
      cost: 12.382
      last: 2026-12-30T10:56:31Z
    - type: verifier
      runs: 3
      calls: 25
      cost: 1.573
      last: 2026-12-30T11:38:57Z
  models:
    - model: claude-opus-5-5
      input: 2299
      output: 245969
      cache_read: 43531348
      cache_write: 981235
      cost: 19.8038
    - model: claude-sonnet-5-6
      input: 58
      output: 31689
      cache_read: 2183299
      cache_write: 415070
      cost: 1.573
  strategic:
    - kind: planner
      seconds: 636
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 44
          output: 14175
          cache_read: 1843633
          cache_write: 89197
          cost: 1.366
        - model: claude-opus-5-6
          input: 52
          output: 40140
          cache_read: 7888027
          cache_write: 364009
          cost: 5.2927
    - kind: orchestrator
      seconds: 469
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 31
          output: 227
          cache_read: 1165402
          cache_write: 94879
          cost: 0.4744
        - model: claude-opus-5-6
          input: 48
          output: 253
          cache_read: 2077554
          cache_write: 352550
          cost: 3.0579
        - model: claude-sonnet-5-6
          input: 22
          output: 109
          cache_read: 1123258
          cache_write: 160658
          cost: 0.6787
forecast:
  duration: 1h25m
  delivery: 2026-12-30T11:57:00Z
  basis: "Its own forecast of 1h25m; 3rd in the pull order with an in-progress limit of 4, behind S-1051, S-1054, S-1089, S-1090, S-0241 and S-1050."
  by: flai
  at: 2026-12-30T09:01:55Z
finalized:
  by: alex
  at: 2026-12-30T06:07:44Z
evidence:
  - criterion: A board card's parent epic and each story its hold line names are links, and no link sits inside another. The rest of the card still opens the item, and keyboard focus reaches the card and each inner link in order.
    commit: 0f8376aed9dd1d023be7c8056518c455c780ba53
    files: [flaiover/src/lib/components/BoardCard.svelte, flaiover/src/routes/board/+page.svelte, flaiover/e2e/board-layout.e2e.ts]
    test: "BoardCard.svelte.test.ts 'its links' (finds no a a) and cardmenu.svelte.test.ts; close-out passed at 0f8376a"
    by: agent-S-1052
    at: 2026-12-30T11:40:34Z
  - criterion: "The story named in a card's asked line and the holder story in its share line are links. `holdLine`, `askedLine`, and `shareLine` in `lib/activity.ts` give the renderers the IDs rather than a joined string."
    commit: 0f8376aed9dd1d023be7c8056518c455c780ba53
    files: [flaiover/src/lib/activity.ts, flaiover/src/lib/components/BoardCard.svelte]
    test: "activity.test.ts holdLine/askedLine/shareLine return {words, ids}; BoardCard.svelte.test.ts asked and shared cases"
    by: agent-S-1052
    at: 2026-12-30T11:40:34Z
  - criterion: "`MergeQueue.svelte` links the stories in the batch, in each bisection step, in queue order, held back, set aside, and closing out, those of the batch that fills, and the story a batch fails with. flai's text there links its IDs: a hold's reason, a batch's or a step's summary, why a batch was dropped, and what a closing-out story waits for."
    commit: 0f8376aed9dd1d023be7c8056518c455c780ba53
    files: [flaiover/src/lib/components/MergeQueue.svelte]
    test: MergeQueue.svelte.test.ts S-1052 block and the hold-refusal test
    by: agent-S-1052
    at: 2026-12-30T11:40:34Z
  - criterion: "`PublishBanner.svelte` links the stories left out of any release and the items in each component's release plan, and the IDs in why a story is left out and in a refused publish."
    commit: 0f8376aed9dd1d023be7c8056518c455c780ba53
    files: [flaiover/src/lib/components/PublishBanner.svelte]
    test: PublishBanner.svelte.test.ts
    by: agent-S-1052
    at: 2026-12-30T11:40:34Z
  - criterion: "`CancelConfirm.svelte` links the items the cancellation takes along, those in review, the threads it resolves, and the items left with a narrative, branch, or worktree; the item it acts on stays text, and flai's refusal links its IDs. `LaneMoveDialog.svelte` links each story in its checkbox labels, and a click on the link opens the story rather than toggling the box."
    commit: 0f8376aed9dd1d023be7c8056518c455c780ba53
    files: [flaiover/src/lib/components/CancelConfirm.svelte, flaiover/src/lib/components/LaneMoveDialog.svelte]
    test: CancelConfirm.svelte.test.ts and the new LaneMoveDialog.svelte.test.ts (link click leaves the box unticked)
    by: agent-S-1052
    at: 2026-12-30T11:40:34Z
  - criterion: "The board page's pull order answer and its `pull order:` line link each story."
    commit: 0f8376aed9dd1d023be7c8056518c455c780ba53
    files: [flaiover/src/routes/board/+page.svelte]
    test: board.svelte.test.ts 'the pull order links each story'
    by: agent-S-1052
    at: 2026-12-30T11:40:34Z
  - criterion: "Component tests cover each of these, including a card test that finds two links and no nested `<a>`. `LaneMoveDialog.svelte` gains a test file."
    commit: 0f8376aed9dd1d023be7c8056518c455c780ba53
    files: [flaiover/src/lib/components/BoardCard.svelte.test.ts, flaiover/src/lib/activity.test.ts, flaiover/src/lib/components/MergeQueue.svelte.test.ts, flaiover/src/lib/components/PublishBanner.svelte.test.ts, flaiover/src/lib/components/CancelConfirm.svelte.test.ts, flaiover/src/lib/components/LaneMoveDialog.svelte.test.ts, flaiover/src/routes/board/board.svelte.test.ts]
    test: flaiover tier (vitest) passed in the close-out at 0f8376a
    by: agent-S-1052
    at: 2026-12-30T11:40:34Z
  - criterion: "`design/system/flaiover-dashboard.md` gains one paragraph, `Board cards`, under `### Links to artifact IDs`, saying how a card holds a second link."
    commit: 0f8376aed9dd1d023be7c8056518c455c780ba53
    files: [design/system/flaiover-dashboard.md]
    test: markdown and design-routes tiers passed in the close-out at 0f8376a
    by: agent-S-1052
    at: 2026-12-30T11:40:34Z
---
# S-1052 The board card, the merge queue, the publish banner, and the cancel and lane dialogs link every item ID they name

## Goal

Every ID the board and the release flow show, other than a card's own, is a link to the item it names. A board card is one `<a>` today, so its parent epic and the stories its hold line waits for cannot be links without invalid markup. The card gets a layout that allows a second link, such as a stretched link, and keeps its whole face clickable.

This is table B of E-0044's inventory, with the board page's pull order lines.

## Acceptance criteria

- [x] A board card's parent epic and each story its hold line names are links, and no link sits inside another. The rest of the card still opens the item, and keyboard focus reaches the card and each inner link in order.
- [x] The story named in a card's asked line and the holder story in its share line are links. `holdLine`, `askedLine`, and `shareLine` in `lib/activity.ts` give the renderers the IDs rather than a joined string.
- [x] `MergeQueue.svelte` links the stories in the batch, in each bisection step, in queue order, held back, set aside, and closing out, those of the batch that fills, and the story a batch fails with. flai's text there links its IDs: a hold's reason, a batch's or a step's summary, why a batch was dropped, and what a closing-out story waits for.
- [x] `PublishBanner.svelte` links the stories left out of any release and the items in each component's release plan, and the IDs in why a story is left out and in a refused publish.
- [x] `CancelConfirm.svelte` links the items the cancellation takes along, those in review, the threads it resolves, and the items left with a narrative, branch, or worktree; the item it acts on stays text, and flai's refusal links its IDs. `LaneMoveDialog.svelte` links each story in its checkbox labels, and a click on the link opens the story rather than toggling the box.
- [x] The board page's pull order answer and its `pull order:` line link each story.
- [x] Component tests cover each of these, including a card test that finds two links and no nested `<a>`. `LaneMoveDialog.svelte` gains a test file.
- [x] `design/system/flaiover-dashboard.md` gains one paragraph, `Board cards`, under `### Links to artifact IDs`, saying how a card holds a second link.

## Tasks
- T-4467 A board card holds its parent epic, hold line, asked line, and share line as links beside the card's own link
- T-4469 The merge queue and the publish banner link each story and item they list
- T-4470 The cancel and lane move dialogs and the board page's pull order lines link each item they name
- T-4471 The dashboard design says how a board card holds a second link

## Notes

The epic's proposed story 3. The board page's action notices are `DismissibleNotice`'s, which S-1049 changes; this story changes only the page's pull order lines, which the explorer found outside the inventory.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `BoardCard.svelte`, its test, and its examples file | Declared. Criteria 1, 2, and 7. Layout: the card's one `<a>` wraps the ID, the hold line, and the parent; the asked and share lines already sit outside it, in the talks block. |
| `lib/activity.ts` and its test | Declared. Criterion 2: `holdLine`, `askedLine`, and `shareLine` live there, and only `BoardCard.svelte` calls them. |
| `MergeQueue.svelte`, `PublishBanner.svelte`, `CancelConfirm.svelte`, and their tests | Declared. Criteria 3, 4, 5, and 7: table B's rows. |
| `LaneMoveDialog.svelte` and `LaneMoveDialog.svelte.test.ts` (new test) | Declared. Criteria 5 and 7. The dialog is tested only through the board page today. |
| `routes/board/+page.svelte` and `board.svelte.test.ts` | Declared. Criterion 6: the `pull order:` line. Layout: the page also finds a card by `a[data-id=…]` to focus it and to step through it by key, and the board test drags `a[data-id=…]` and looks for a card's approval line inside it. |
| `routes/board/cardmenu.svelte.test.ts` | Declared, layout. It finds a card's link by `a[data-id=…]`. |
| `flaiover/e2e/board-layout.e2e.ts` | Added on 2026-12-29, criterion 1. A browser shows what jsdom cannot: a click through the overlay and the keyboard order. No tier runs it. |
| `design/system/flaiover-dashboard.md` | Declared. Criterion 8: its own paragraph under S-1048's section. Its paragraph on a held story also says "The card is one link, so the IDs on it are not", which this story makes false. |
| `docs/users/flaiover.md` | Added on 2026-12-29, co-change (62%) and design. Its Board section says "The whole card is one link to the item, so the parent ID is not a link of its own", which this story makes false. |

Not taken from co-change: `design/system/flai-cli.md` (31%), `docs/users/flai.md` (29%), `docs/operators/index.md` (22%), and the other flai, workflow, and template files `flai touches suggest` lists, since no flai behaviour or setting changes; `routes/items/[id]/+page.svelte` (8%), which uses `CancelConfirm.svelte` and needs no change; `lib/server/board.ts` (4%), since the board's data does not change; the examples files of `MergeQueue`, `PublishBanner`, `CancelConfirm`, and `LaneMoveDialog`, since no props change. No folder touch.

Revisited by planner-S-1052 on 2026-12-29, against main at `ba366f8ac`. All the touches exist but the new test file. What the code says about the plan:

- Seven details lines and each agent dot have a tooltip (`title`) and sit inside the card's `<a>`. A link stretched over the face covers them, so their tooltips would stop showing unless they sit above it.
- With a stretched link, a drag that starts on the `<a>` draws the link's own text as its image, not the card.
- jsdom lays nothing out, so no component test sees either. Only a browser test can.
- The pull order answer is a `DismissibleNotice`, which links its IDs once S-1049 lands, so only the `pull order:` line needs a change here.
- A refused hold of the merge queue (`holdError`) is flai's text, drawn plain today. T-4469 now names it.
- `IdLink` takes no target. The layout's `tagLinks` gives every link under it the project, so a link that opens a new tab can be a plain `<a>` with `idHref`.
- `left_behind` in the cancel dialog may list the item it acts on, which stays text.
- S-1067, in progress, adds the line `Awaiting you on TH-nnnn` to the card's talks block and a tooltip to `BLOCKED`. S-1071, accepted during this run, changed other lines of the board page.

The changes these ask for in T-4467, T-4469, T-4470, and T-4471 were approved on TH-1734 and are written in the tasks. The drag on the card's outer element replaces the line settled on TH-1599.

Tasks and layers:

- Layer 1: T-4467.
- Layer 2: T-4469 and T-4471, both after T-4467. T-4469 shares no path with T-4467, but both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732). T-4471 changes only documents, and describes the layout T-4467 builds.
- Layer 3: T-4470, after T-4467, which changes the same board page and test, and after T-4469, for the same reason as above.

`after`: S-1048 and S-1049. This story reads S-1048's `IdLink.svelte` and `lib/idlinks.ts`, and S-1049's `LogText.svelte`, which links IDs, for flai's text in the merge queue, the publish banner, and the cancel dialog.

Revisited by planner-E-0044 on 2026-12-29. S-1046 and the queue's stories added lists and texts the inventory lacks: the stories set aside, those of the batch that fills, the story a batch fails with, and flai's reasons and summaries. They joined criteria 3, 4, and 5, since they sit on the lines this story changes.

Figures:

- Forecast 1h25m, raised from `flai forecast`'s 56m (124 s per unit over size 27). The card's change from one anchor to a layout with several keeps its tooltips, drag, menu, focus order, and the board page's selectors, which a count of criteria and touches does not weigh. Ten done flaiover-only stories of four to seven criteria took 46m to 80m of agent time: S-1022 46m, S-0955 47m, S-0947 51m, S-1032 52m, S-1020 59m, S-0948 62m, S-0949 70m, S-1037 74m, S-1036 77m, S-1038 80m. This one has eight criteria over six components.
- Delivery 2026-12-30T12:38Z, flai's own for 1h25m. flai moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where the orchestrator's recommendation of `time_lost_per_cycle: 1h` on E-0044 awaits the operator. The value is written once it is set.
- 2026-12-30T11:45:12Z: moved to validate: approved by orchestrator at 2026-12-30T11:44:08Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: d24d84bddcd8956945d6843a32849f12f3726192
- Lane: S-1052-20261230T114513Z
- Enqueued verified: 0f8376aed9dd1d023be7c8056518c455c780ba53
- At: 2026-12-30T11:47:05Z

Verdict: pass, all 8 criteria met, no blocking findings, verified at 0f8376aed9dd1d023be7c8056518c455c780ba53

- 1: flaiover/src/lib/components/BoardCard.svelte, flaiover/src/routes/board/+page.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, flaiover/src/routes/board/cardmenu.svelte.test.ts, flaiover/e2e/board-layout.e2e.ts
- 2: flaiover/src/lib/activity.ts, flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/activity.test.ts, flaiover/src/lib/components/BoardCard.svelte.test.ts
- 3: flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts
- 4: flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts
- 5: flaiover/src/lib/components/CancelConfirm.svelte, flaiover/src/lib/components/LaneMoveDialog.svelte, flaiover/src/lib/components/CancelConfirm.svelte.test.ts, flaiover/src/lib/components/LaneMoveDialog.svelte.test.ts
- 6: flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts
- 7: flaiover/src/lib/components/BoardCard.svelte.test.ts, flaiover/src/lib/activity.test.ts, flaiover/src/lib/components/MergeQueue.svelte.test.ts, flaiover/src/lib/components/PublishBanner.svelte.test.ts, flaiover/src/lib/components/CancelConfirm.svelte.test.ts, flaiover/src/lib/components/LaneMoveDialog.svelte.test.ts, flaiover/src/routes/board/board.svelte.test.ts
- 8: design/system/flaiover-dashboard.md
