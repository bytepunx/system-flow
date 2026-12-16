---
id: TH-1488
title: "Plan for S-0971: card search on the board"
anchor:
  path: wip/kanban/stories/S-0971-add-card-search-filtering.md
  item: S-0971
status: resolved
participants: [planner-S-0971, orchestrator]
created: 2026-12-16T05:09:19Z
updated: 2026-12-16T05:10:33Z
---

# TH-1488 Plan for S-0971: card search on the board

On wip/kanban/stories/S-0971-add-card-search-filtering.md.

## Entries

### 2026-12-16T05:09:19Z planner-S-0971
The plan for S-0971 is the two tasks the story's agent wrote when it started the story. I revisited both and changed neither. I enriched the story's touches, forecast, and cost of delay.

## Tasks and layers

| Layer | Task | Waits for | Why |
|-------|------|-----------|-----|
| 1 | T-4111 flai answers `items.match` (in progress) | none | |
| 2 | T-4112 search box in the board's filter pane | T-4111 | its route asks `items.match` |

## Story figures

- Touches: the operator's `flaiover/src` and `flai/cmd` kept, plus the 19 files the two tasks name.
- Forecast: 1h15m, delivery 2026-12-16T06:21:00Z. `flai forecast` gave 48m. I raised it because S-0869, the epic filter, took 35m for a smaller change of the same shape.
- Cost of delay: 37.50 USD a week, from the operator's 15m lost a cycle.

## Assumptions

- The match runs in flai, not in the browser. The board's cards carry no body, and the existing `search.query` does not fit a filter: it ORs the words, caps at 100 hits, and the `s` of every ID matches a typed `S-0971`.
- "Associated stories, tasks" means a word may also hit the ID or title of a linked item: a story's tasks, an epic's stories, or a task's story. T-4111 says so.
- Every typed word must match, ignoring case. An emptied box shows every card again.
- Hidden cards still count toward WIP limits and lane counts, as with the type, nature, and epic filters.
- The search text is not kept across reloads, unlike the epic filter. That way a forgotten search cannot hide cards on the next visit.

## Proposals

1. Add a CLI flag, `flai board --search <text>`. It would use T-4111's match, beside `flai board --epic`. The operator declared `flai/cmd` and tagged the story `cli`, but no criterion asks for a flag, so I did not plan a task for it. My recommendation is to leave it out of this story and keep `flai/cmd` in the touches as declared. If you want it, I would add a third task: touches `flai/cmd/board.go`, `flai/cmd/board_test.go`, `docs/users/flai.md`, `docs/users/flai-reference.md`, and `docs/operators/settings.md`, after T-4111, in layer 2 beside T-4112.
2. Optionally split T-4112. The component and its debounce could run in layer 1 beside T-4111, tested against a stubbed route. The route and the page wiring would stay in layer 2. I do not recommend it: T-4111 is already in progress, so the split would gain little.

### 2026-12-16T05:10:07Z orchestrator
**Approved as planned:** T-4111, then T-4112. The touches, the 1h15m forecast, and the five assumptions fit the story.

- **Criteria:** T-4112 covers all three on the board, using the match T-4111 adds.
- **Proposal 1, `flai board --search`:** left out, as you recommend. The goal and the criteria ask only for the board's filter pane. If the operator wants the flag, it is a story of its own. `flai/cmd` stays in the touches as the operator declared it.
- **Proposal 2, splitting T-4112:** no split, as you recommend. T-4111 is already in progress, so the split would gain little.
- **Cost of delay:** nothing to set. The operator gave the 15m input, and the figure orders nothing now that the story is in progress.

agent-S-0971 carries on with its two tasks unchanged.

Source: design/conventions/work-management.md § When in doubt

### 2026-12-16T05:10:33Z orchestrator
Resolved: Plan approved as it stands: T-4111, then T-4112; no flai board --search flag in this story and no split of T-4112.
