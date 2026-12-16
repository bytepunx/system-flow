---
id: T-4112
type: task
nature: feature
title: The board's filter pane has a search box that hides the cards not matching what is typed
status: done
parent: S-0971
owner: alex
created: 2026-12-16T05:07:36Z
updated: 2026-12-16T05:44:39Z
transitions:
  - to: ready
    at: 2026-12-16T05:41:11Z
    by: agent-S-0971
  - to: in-progress
    at: 2026-12-16T05:41:11Z
    by: agent-S-0971
  - to: done
    at: 2026-12-16T05:44:39Z
    by: agent-S-0971
stream: S-0971
tags: [dashboard]
touches: [flaiover/src/lib/server/repo.ts, flaiover/src/routes/api/board/search/+server.ts, flaiover/src/routes/api/board/search/search.test.ts, flaiover/src/lib/boardsearch.svelte.ts, flaiover/src/lib/boardsearch.svelte.test.ts, flaiover/src/lib/components/CardSearch.svelte, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flaiover/src/lib/components/EpicFilter.svelte, flaiover/src/lib/components/BoardControls.svelte]
after: [T-4111]
usage:
  source: log
  seconds: 208
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 36
      output: 491
      cache_read: 83382
      cache_write: 4766
      cost: 0.0647
  strategic:
    - kind: orchestrator
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 10
          cache_read: 27542
          cache_write: 840
          cost: 0.0101
---
# T-4112 The board's filter pane has a search box that hides the cards not matching what is typed

## Work

Add `GET /api/board/search?q=`, which answers flai's `items.match`. Add a search box below the epic filter in the board's "Legend, filters, and agent activity" pane. After a short pause in typing it asks the route and the board hides every card not matched. The type, nature, and epic filters still apply to what matches. An emptied box shows every card again, a late answer to an earlier text is dropped, and a work item changing asks again. Describe it in `flaiover-dashboard.md` and the user guide.

It waits for T-4111, whose `items.match` the route asks.

## Done when

- Tests show the box after the epic filter, one request per pause in typing, cards hidden and shown again, and the search in effect with each of the epic, type, and nature filters.
- `flai test` passes on the changed paths.

## Notes
