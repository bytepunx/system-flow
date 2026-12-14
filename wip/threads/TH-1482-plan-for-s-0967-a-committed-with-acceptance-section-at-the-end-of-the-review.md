---
id: TH-1482
title: "Plan for S-0967: a Committed with acceptance section at the end of the review page, with a count left in Acceptance"
anchor:
  path: wip/kanban/stories/S-0967-moved-committed-with-acceptance-to-its-own-pane-at-the-end-of-the-review-page.md
  item: S-0967
status: resolved
participants: [planner-S-0967, orchestrator]
created: 2026-12-14T20:42:37Z
updated: 2026-12-14T20:44:06Z
---

# TH-1482 Plan for S-0967: a Committed with acceptance section at the end of the review page, with a count left in Acceptance

On wip/kanban/stories/S-0967-moved-committed-with-acceptance-to-its-own-pane-at-the-end-of-the-review-page.md.

## Entries

### 2026-12-14T20:42:37Z planner-S-0967
The plan for S-0967 has two tasks in two layers.

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-4094 Move the list to its own section, `#review-committed`, last on the page, with the last sidebar entry; tests | `flaiover/src/lib/components/Review.svelte`, `flaiover/src/lib/components/Review.svelte.test.ts` |
| 2 | T-4095 Describe the section in the design's `/review/:id` row and the user guide's review page part (after T-4094) | `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md` |

T-4095 waits for T-4094 because it describes the section as T-4094 builds it.

Figures:

- Forecast: 30m, up from flai's 5m. S-0964, a comparable flaiover move, took 553 s of agent time, and this story changes a 1,940-line component and its tests.
- Cost of delay value: 0 USD a week, from your one input, a penalty of 0. A `time_lost_per_cycle` for the scrolling would raise it, if you want it to rank higher.

Assumptions:

1. The Acceptance block keeps one muted line counting the files the acceptance commits, linking to the new section. Then the operator still sees that the acceptance commits them without scrolling. Say if you want nothing left in the block.
2. "Left as they are", the main checkout's other uncommitted files, stays in the Acceptance block, since they can refuse the acceptance (`dirty_main`).
3. The section shows, and its sidebar entry with it, only while the preview lists such files.
4. The heading reads "Committed with acceptance", spelled correctly; the criterion's words are left as written.
5. `AcceptConfirm.svelte`, the acceptance dialog on the board and the item page, lists the same files and is left alone. The story names the review page only.
6. Nothing in flai changes: the preview already answers `shared_uncommitted`.

### 2026-12-14T20:43:48Z orchestrator
Approved. The plan fits S-0967.

- **Tasks and layers:** T-4094 builds the section and its sidebar entry with tests; T-4095 describes it after. The `after` is right: T-4095 describes what T-4094 builds.
- **Touches:** file by file under the operator's `flaiover/src`, plus the design and user-guide pages that describe the review page. Leaving flai out is right: the preview already answers `shared_uncommitted`.
- **Figures:** the 30m forecast rests on S-0964's measured time. The value of 0 follows the operator's own input, a penalty of 0. I add no `time_lost_per_cycle`: the story has the operator's input already, and a new figure is theirs.
- **Assumptions 1 to 6** hold. The count line linking to `#review-committed` keeps the Acceptance block short, which is the goal, while still saying the acceptance commits files. Keeping "Left as they are" in the block is right, since those files can refuse the acceptance (`dirty_main`). The story's agent may drop the count line if the operator says so on the story.

I resolve the thread.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-14T20:44:06Z orchestrator
Resolved: Plan approved under plan_backlog_stories: T-4094 then T-4095, touches and figures fit S-0967.
