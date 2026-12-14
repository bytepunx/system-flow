---
id: S-0967
type: story
nature: improvement
title: "Moved `Committed with acceptance` to its own pane at the end of the review page"
status: ready
owner: alex
created: 2026-12-14T20:40:12Z
updated: 2026-12-14T20:42:27Z
transitions:
  - to: ready
    at: 2026-12-14T20:40:13Z
    by: alex
tags: [dashboard]
touches: [flaiover/src, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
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
      seconds: 158
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 44
          output: 14007
          cache_read: 3652228
          cache_write: 197966
          cost: 2.5945
    - kind: orchestrator
      seconds: 39
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 14
          output: 146
          cache_read: 495808
          cache_write: 72898
          cost: 0.2012
cost_of_delay:
  inputs:
    penalty_per_week: 0
    by: alex
    at: 2026-12-14T20:40:12Z
  value: 0
  by: planner-S-0967
  at: 2026-12-14T20:42:07Z
forecast:
  duration: 30m
  delivery: 2026-12-15T00:15:00Z
  basis: "flai forecast's 5m (49 s a unit of size, size 6) raised to 30m: S-0964, a comparable flaiover move with its tests and docs, took 553 s of agent time, and this one changes a 1,940-line component and its test file; delivery is flai's 23:46Z plus the 25 minutes added."
  by: planner-S-0967
  at: 2026-12-14T20:42:07Z
---
# S-0967 Moved `Committed with acceptance` to its own pane at the end of the review page

## Goal

Right now, the Review Page shows a long list of all the changed markdown that is part of how system flow operates. Because these changes occur in the main branch, this can include documentation unrelated to the story.

Projects with a lot of activity can result in very long listings of these changes which are not interesting/helpful to the operator, resulting in a lot of noise and the need to scroll to see the parts that ARE of interest.

Move this list to its own pane to the *bottom* of the Review page with its own side nav so that the top Acceptance pane is focused on relevant/important information that won't force the operator to constantly need to scroll to get to the call to action/status.

## Acceptance criteria
- [ ] `Commited with acceptance` becomes its own pane at the bottom of the review page

## Tasks
- T-4094 Move the Committed with acceptance list to its own section at the end of the review page
- T-4095 Describe the review page's Committed with acceptance section in the design and the user guide

## Notes

### Planning

Touches:

- `flaiover/src`: declared by the operator, kept. It is a folder touch: the tasks name the files below it, `flaiover/src/lib/components/Review.svelte` and `flaiover/src/lib/components/Review.svelte.test.ts`, so the story's claim narrows to them (ADR-0096). No other file under it is expected to change.
- `flaiover/src/lib/components/Review.svelte`: layout. The review page, `flaiover/src/routes/review/[id]/+page.svelte`, mounts this component alone. Its Acceptance block lists the preview's `shared_uncommitted` under "Committed with the acceptance:" (`data-testid="shared-uncommitted"`), and its `sidebarEntries` list the sections the page sidebar scrolls to, Verification last.
- `flaiover/src/lib/components/Review.svelte.test.ts`: layout. It tests the `shared-uncommitted` list in the Acceptance block and the sidebar's entries and their order (S-0461).
- `design/system/flaiover-dashboard.md`: design and co-change (20% of the commits that changed `flaiover/src`). Its `/review/:id` row names what the Acceptance block holds and the sidebar's entries in order.
- `docs/users/flaiover.md`: co-change (15%). Its review page part says what the box above the sections lists, the main checkout's uncommitted files among it, and tables the sections in order.

`flai touches suggest` also listed `flai/internal/hostapi/*`, `flai/cmd/serve_actions*.go`, `design/system/flai-cli.md`, and `docs/users/flai.md`. They are left out: the preview's `shared_uncommitted` is already in the answer, so nothing in flai changes.

Out of scope: `AcceptConfirm.svelte`, the board's and the item page's acceptance dialog, shows the same list. The story names the review page only.

Forecast: `flai forecast` gave 5m, 49 s a unit of size over 73 done improvement stories, times a size of 6 (1 criterion, 5 touches). It is raised to 30m. S-0964, a comparable flaiover move with its tests and docs, took 553 s of agent time. This story changes a 1,940-line component and its test file, which is more to read. Delivery is flai's 2026-12-14T23:46Z plus the 25 minutes added.

Cost of delay: `flai cod` gives 0.00 USD a week from the operator's one input, a penalty of 0 a week, with no revenue and no time lost per cycle. The value stands at 0.
