---
id: S-0869
type: story
nature: improvement
title: Add a way to filter the story's on the board by their parent epic
status: done
owner: alex
created: 2026-12-04T18:44:40Z
updated: 2026-12-04T19:16:42Z
transitions:
  - to: ready
    at: 2026-12-04T18:44:41Z
    by: alex
  - to: in-progress
    at: 2026-12-04T18:44:46Z
    by: agent-S-0869
  - to: review
    at: 2026-12-04T19:15:16Z
    by: agent-S-0869
  - to: done
    at: 2026-12-04T19:16:42Z
    by: orchestrator
tags: [dashboard, cli]
touches: [flaiover/src, flai/cmd, design/system/flai-cli.md, docs/operators/settings.md, docs/users/flai-reference.md, docs/users/flai.md, flai/internal/workitem/boardview.go, flai/internal/workitem/boardview_test.go, design/system/flaiover-dashboard.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1840
  priced_by: harness
  turns:
    - day: 2026-12-04
      ceremony: 3
      work: 45
  models:
    - model: claude-opus-5-5
      input: 228
      output: 61984
      cache_read: 16866601
      cache_write: 677655
      cost: 8.8582
  strategic:
    - kind: planner
      seconds: 63
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 32
          output: 6061
          cache_read: 821867
          cache_write: 66020
          cost: 0.8139
    - kind: orchestrator
      seconds: 97
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 32
          output: 290
          cache_read: 896018
          cache_write: 194752
          cost: 0.3567
        - model: claude-sonnet-5-5
          input: 4
          output: 40
          cache_read: 13651
          cache_write: 30313
          cost: 0.0364
cost_of_delay:
  inputs:
    penalty_per_week: 50
    by: alex
    at: 2026-12-04T18:44:40Z
  value: 50
  by: planner-S-0869
  at: 2026-12-04T19:05:32Z
forecast:
  duration: 35m
  delivery: 2026-12-04T19:20:00Z
  basis: "flai forecast's 25m (median 111 s per unit over 201 done improvement stories, size 13) raised to the 19.5m of work recorded by 19:04 plus a close-out of about 12m, as S-0867's and S-0868's took"
  by: planner-S-0869
  at: 2026-12-04T19:05:32Z
---
# S-0869 Add a way to filter the story's on the board by their parent epic

## Goal

The operator may wish to filter the board's stories to show only those belonging to a specific epic.

Add an interface to the board that allows the operator to select an epic as a board filter so that only related stories (and tasks) for that epic are visible.

Also add a context menu option for epic cards that allows the operator to filter to board based on that epic and reflect that change in the board's epic filter control.

## Acceptance criteria
- [x] An operator can select an epic to filter the board's stories and tasks by (all tasks and stories not belonging to the selected epic are hidden)
- [x] An operator can right-click an epic card and filter the board for that epic if the filter by card menu is selected
- [x] Removing the filter should be as simple as choosing "None" from the list of available epics
- [x] The only epics that should appear as potential filter options should be those that are active and not archived or cancelled

## Tasks
- T-3707 flai: board cards name their epic, and flai board --epic shows one epic's items
- T-3708 flaiover: the board's epic filter and the epic card's Filter by this epic

## Notes

### Planning

Planned after the work, on TH-1353's note that S-0869 had no forecast duration and no cost of delay value. Both tasks were written by the story's agent and are done, so no task was added or changed.

Touches, all kept as declared:

- `flaiover/src` and `flai/cmd`: declared by the operator at creation. Folder touches kept as written; the claim narrows them to the files T-3707 and T-3708 name (ADR-0096), and the branch changes no file under them that the tasks leave out.
- `flai/internal/workitem/boardview.go`, `flai/internal/workitem/boardview_test.go`: declared by the story's agent; layout, where board cards are built.
- `design/system/flai-cli.md`, `design/system/flaiover-dashboard.md`: declared; design, the documents that describe `flai board` and the board page.
- `docs/users/flai.md`, `docs/users/flai-reference.md`, `docs/operators/settings.md`: declared; the user guide, the generated command reference, and the settings index a new flag regenerates.
- `flai touches suggest` lists co-change paths (`docs/users/flaiover.md` 12%, `docs/operators/index.md` 11%, and below); none is added, since the branch is written and changes none of them.

Figures:

- Forecast 35m, delivery 2026-12-04T19:20:00Z. `flai forecast` gives 25m from the median of 111 s per unit of size over 201 done improvement stories, size 13. Raised because 19.5m of work were recorded by 19:04 and the close-out, running since 19:04:37, took 12m18s on S-0867 and 11m34s on S-0868.
- Cost of delay 50 USD a week, as `flai cod` works it out from the operator's only input, a penalty of 50 USD a week. It stands.

### Accepted by the orchestrator

- Verified: 2e6a761326d37770dd79708302854d98f359f38b
- At: 2026-12-04T19:16:42Z

Verdict: pass at 2e6a761326d37770dd79708302854d98f359f38b
- 1: flaiover/src/lib/boardepic.svelte.ts, flaiover/src/lib/components/EpicFilter.svelte, flaiover/src/routes/board/+page.svelte, flaiover/src/lib/server/board.ts, flai/internal/workitem/boardview.go, flai/cmd/board.go
- 2: flaiover/src/lib/cardmenu.ts, flaiover/src/lib/components/CardMenu.svelte, flaiover/src/routes/board/+page.svelte
- 3: flaiover/src/lib/components/EpicFilter.svelte, flaiover/src/lib/boardepic.svelte.ts
- 4: flaiover/src/lib/boardepic.svelte.ts, flaiover/src/lib/cardmenu.ts
