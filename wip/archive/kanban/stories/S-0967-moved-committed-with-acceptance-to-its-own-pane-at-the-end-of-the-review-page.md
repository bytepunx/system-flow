---
id: S-0967
type: story
nature: improvement
title: "Moved `Committed with acceptance` to its own pane at the end of the review page"
status: done
owner: alex
created: 2026-12-14T20:40:12Z
updated: 2026-12-14T23:10:04Z
transitions:
  - to: ready
    at: 2026-12-14T20:40:13Z
    by: alex
  - to: in-progress
    at: 2026-12-14T23:00:19Z
    by: agent-S-0967
  - to: review
    at: 2026-12-14T23:08:27Z
    by: agent-S-0967
  - to: done
    at: 2026-12-14T23:10:04Z
    by: orchestrator
tags: [dashboard]
touches: [flaiover/src, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 495
  priced_by: harness
  turns:
    - day: 2026-12-14
      ceremony: 3
      work: 27
  subagents:
    - type: general-purpose
      runs: 1
      calls: 10
      cost: 0.2416
      last: 2026-12-14T23:01:21Z
  models:
    - model: claude-opus-5-5
      input: 90
      output: 16970
      cache_read: 6858552
      cache_write: 288112
      cost: 3.8818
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
      seconds: 119
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 32
          output: 305
          cache_read: 1112743
          cache_write: 121151
          cost: 0.4371
        - model: claude-sonnet-5-5
          input: 4
          output: 491
          cache_read: 32749
          cache_write: 3991
          cost: 0.0315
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
  delivery: 2026-12-15T00:19:00Z
  basis: "Its own forecast of 30m; 1st in the pull order with an in-progress limit of 2, behind S-0965 and S-0966."
  by: flai
  at: 2026-12-14T22:47:38Z
---
# S-0967 Moved `Committed with acceptance` to its own pane at the end of the review page

## Goal

Right now, the Review Page shows a long list of all the changed markdown that is part of how system flow operates. Because these changes occur in the main branch, this can include documentation unrelated to the story.

Projects with a lot of activity can result in very long listings of these changes which are not interesting/helpful to the operator, resulting in a lot of noise and the need to scroll to see the parts that ARE of interest.

Move this list to its own pane to the *bottom* of the Review page with its own side nav so that the top Acceptance pane is focused on relevant/important information that won't force the operator to constantly need to scroll to get to the call to action/status.

## Acceptance criteria
- [x] `Commited with acceptance` becomes its own pane at the bottom of the review page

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

### Accepted by the orchestrator

- Verified: bc749ac7fc46c968c0fcb9b7c5a2e7c7dddab3da
- At: 2026-12-14T23:10:04Z

Verdict: pass at bc749ac7fc46c968c0fcb9b7c5a2e7c7dddab3da
- 1: flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md
