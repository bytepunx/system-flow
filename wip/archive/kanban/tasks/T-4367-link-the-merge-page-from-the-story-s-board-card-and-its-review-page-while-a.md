---
id: T-4367
type: task
nature: feature
title: Link the merge page from the story's board card and its review page while a rebase merge is open
status: done
parent: S-1028
owner: alex
created: 2026-12-22T14:02:36Z
updated: 2026-12-23T01:43:34Z
transitions:
  - to: ready
    at: 2026-12-23T01:30:53Z
    by: agent-S-1028
  - to: in-progress
    at: 2026-12-23T01:30:53Z
    by: agent-S-1028
  - to: done
    at: 2026-12-23T01:35:22Z
    by: agent-S-1028
stream: S-1028
tags: [dashboard]
touches: [flaiover/src/lib/server/board.ts, flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/components/flaiover/src/lib/components/BoardCard.examples.json, flaiover/src/lib/server/project-events.test.ts, flaiover/src/lib/server/repo.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts]
after: [T-4365, T-4366]
usage:
  source: log
  seconds: 269
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 238
      output: 21148
      cache_read: 3312160
      cache_write: 113251
      cost: 1.7673
  strategic:
    - kind: orchestrator
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 4
          cache_read: 15727
          cache_write: 412
          cost: 0.006
---
# T-4367 Link the merge page from the story's board card and its review page while a rebase merge is open

## Work

S-1028 criterion 3: the operator finds the merge page from where the story already is.

- Add the card's open rebase merge from T-4365 to the card type in `flaiover/src/lib/server/board.ts`.
- `BoardCard.svelte` shows a line while a merge is open, such as Merging: 2 blocks wait for you, or Merging, as the merger works, which leads to `/merge/[id]`. The card is itself a link, and a link cannot hold another, so follow how the card already offers its conversation link. Show nothing once the merge ends.
- `Review.svelte` shows a notice with a link to the merge page while `GET /api/merge/[id]` (T-4364) answers an open merge. It reads it when the page loads and again on the story's merge notices.
- It waits for T-4365's card field and for T-4366's route, which the typed `resolve('/merge/[id]')` needs.

## Done when

- `BoardCard.svelte.test.ts` shows the link with an open merge and none without.
- `Review.svelte.test.ts` shows the notice and its link with an open merge, none without, and the notice gone after a notice that the merge ended.
- `flai test` on the changed paths passes.

## Notes
