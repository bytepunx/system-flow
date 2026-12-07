---
id: S-0876
type: story
nature: improvement
title: Move the legends and indicators
status: done
owner: alex
created: 2026-12-06T07:38:34Z
updated: 2026-12-06T07:54:32Z
transitions:
  - to: ready
    at: 2026-12-06T07:38:37Z
    by: alex
  - to: in-progress
    at: 2026-12-06T07:38:47Z
    by: agent-S-0876
  - to: review
    at: 2026-12-06T07:49:39Z
    by: agent-S-0876
  - to: done
    at: 2026-12-06T07:54:32Z
    by: alex
tags: [dashboard]
touches: [flaiover/src, flaiover/src/routes/board/+page.svelte, flaiover/src/lib/components/BoardLegend.svelte, flaiover/src/lib/components/BoardLegend.svelte.test.ts, flaiover/src/lib/components/BoardControls.svelte, flaiover/src/lib/components/BoardControls.svelte.test.ts, flaiover/src/lib/boardcontrols.svelte.ts, flaiover/src/lib/boardcontrols.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 662
  priced_by: harness
  turns:
    - day: 2026-12-06
      ceremony: 3
      work: 30
  models:
    - model: claude-opus-5-5
      input: 148
      output: 34176
      cache_read: 8277164
      cache_write: 336309
      cost: 4.7584
  strategic:
    - kind: planner
      seconds: 201
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 58
          output: 16417
          cache_read: 4753086
          cache_write: 191134
          cost: 2.8083
    - kind: orchestrator
      seconds: 35
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 20
          cache_read: 172355
          cache_write: 1309
          cost: 0.0571
cost_of_delay:
  inputs:
    penalty_per_week: 20
    by: alex
    at: 2026-12-06T07:38:34Z
  value: 20
  by: planner-S-0876
  at: 2026-12-06T07:41:46Z
forecast:
  duration: 40m
  delivery: 2026-12-06T08:20:00Z
  basis: flai forecast's 27m (median 113 s per unit over 204 done improvement stories, size 14) raised for a flaiover close-out of 12 to 28 minutes, as S-0869's and S-0874's took
  by: planner-S-0876
  at: 2026-12-06T07:41:46Z
---
# S-0876 Move the legends and indicators

## Goal

For the different legends (nature, type, agents) on the board page change each from a horizontal list to a vertical stack with a thin frame and the title at the top. Place these, the epic filter, and the Agent activity panel inside a collapsing container with an appropriate heading next to the arrow toggle.

## Acceptance criteria
- [x] The legends/controls and agent activity panel are all contained within a collapsible pane
- [x] The collapsed/expanded state persists between page refresh/redraw/navigation events like the toggle choices and epic filter
- [x] The nature, type, and agents control sets are all in containers that stack each item vertically and that align with one another horizontally

## Tasks
- T-3725 Stack each legend group vertically in a thin titled frame
- T-3726 Put the legend, epic filter, and agent activity in a collapsible pane that remembers its state

## Notes

### Planning

Planned while the story was in progress. The story's agent wrote T-3725 and T-3726 at 07:40, and both cover the outcome, so no task was added. T-3726 gained `flaiover/src/routes/board/board.svelte.test.ts`, since the board's tests find the legend, the epic filter, and the agent notice by test ID.

Touches:

- `flaiover/src`: declared by the operator at creation. This folder touch is kept as written, since the story may add files there that no task names yet. Its claim narrows it to the files the tasks name (ADR-0096).
- `flaiover/src/lib/components/BoardLegend.svelte` and its test: declared by T-3725. Layout: the nature, type, and agents groups are one wrapping row there today.
- `flaiover/src/lib/components/BoardControls.svelte`, `flaiover/src/lib/boardcontrols.svelte.ts`, and their tests: declared by T-3726. These are new files for the pane and for its state, kept per browser in `localStorage` as `boardepic.svelte.ts` keeps the epic.
- `flaiover/src/routes/board/+page.svelte`: declared by T-3726. Layout: it places `BoardLegend`, `EpicFilter`, and `HostAgentNotice` above the lanes.
- `flaiover/src/routes/board/board.svelte.test.ts`: layout. It overlaps S-0875's claim, which a trial merge judges.
- `design/system/flaiover-dashboard.md`: design and co-change (20%). Its `/board` row places the legend above the columns and the epic filter beside it.
- `docs/users/flaiover.md`: co-change (15%). Its Board section describes the legend and the agents notice above the columns.
- The other co-change paths `flai touches suggest` lists are under `flai/` and the operator docs. They are left out, since the story changes only the dashboard's board page.

Figures:

- Forecast 40m, delivery 2026-12-06T08:20:00Z. `flai forecast` gives 27m: the median of 113 s per unit of size over 204 done improvement stories, size 14. It is raised because a flaiover close-out takes 12 to 28 minutes: S-0869's took about 12m and S-0874's 27m36s.
- Cost of delay 20 USD a week. `flai cod` works it out from the operator's only input, a penalty of 20 USD a week. It stands.
