---
id: T-3704
type: task
nature: improvement
title: "Remove removals from main from the dashboard: the card's mark, the review's keep controls, and the restore route"
status: done
parent: S-0868
owner: alex
created: 2026-12-03T22:42:54Z
updated: 2026-12-03T23:01:27Z
transitions:
  - to: ready
    at: 2026-12-03T22:43:08Z
    by: agent-S-0868
  - to: in-progress
    at: 2026-12-03T22:43:08Z
    by: agent-S-0868
  - to: done
    at: 2026-12-03T23:01:27Z
    by: agent-S-0868
stream: S-0868
tags: []
touches: [flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/WorktreeUncommitted.svelte, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/board.ts, flaiover/src/lib/server/repo.ts, flaiover/src/lib/server/repo-channel.test.ts, flaiover/src/lib/server/repo-forget.test.ts, "flaiover/src/routes/api/items/[id]/accept/+server.ts", "flaiover/src/routes/api/items/[id]/accept/accept.test.ts", "flaiover/src/routes/api/items/[id]/move/+server.ts", "flaiover/src/routes/api/items/[id]/resolve/resolve.test.ts", "flaiover/src/routes/api/items/[id]/restore/+server.ts", "flaiover/src/routes/api/items/[id]/restore/restore.test.ts", "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", design/system/flaiover-dashboard.md, docs/users/flaiover.md]
usage:
  source: log
  seconds: 1099
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 108
      output: 27920
      cache_read: 7914946
      cache_write: 218372
      cost: 3.3591
---
# T-3704 Remove removals from main from the dashboard: the card's mark, the review's keep controls, and the restore route

## Work

The board card no longer marks a story whose branch undoes main's lines; the review page loses its undone list, its keep-with-reason controls, and their browser storage (`readKept`, `KeptRemoval`); the accept route stops taking `keep_removals`; the restore route and its call go; the item page and the server's board and repo reads drop `undoes_main`. `design/system/flaiover-dashboard.md` stops describing them, its routes table included, so the design-routes test stays true. Layer 1: it touches no Go file and no file the other tasks touch.

## Done when

- `grep -rni "undoes_main\|undoesMain\|keep_removals\|KeptRemoval\|restore" flaiover/src` finds no trace of the feature; `flai test` on the changed paths passes.

## Notes
