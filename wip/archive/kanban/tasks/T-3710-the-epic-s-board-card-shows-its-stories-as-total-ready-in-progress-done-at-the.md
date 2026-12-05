---
id: T-3710
type: task
nature: feature
title: "The epic's board card shows its stories as total: ready|in progress|done at the bottom right"
status: done
parent: S-0870
owner: alex
created: 2026-12-05T19:45:40Z
updated: 2026-12-05T20:00:57Z
transitions:
  - to: ready
    at: 2026-12-05T19:57:47Z
    by: agent-S-0870
  - to: in-progress
    at: 2026-12-05T19:57:47Z
    by: agent-S-0870
  - to: done
    at: 2026-12-05T20:00:56Z
    by: agent-S-0870
stream: S-0870
tags: []
touches: [flaiover/src/lib/server/board.ts, flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, flaiover/src/routes/board/+page.svelte, design/components/flaiover/src/lib/components/BoardCard.examples.json, design/system/flaiover-dashboard.md, flaiover/src/lib/server/repo-channel.test.ts]
after: [T-3709]
usage:
  source: log
  seconds: 189
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 28
      output: 2610
      cache_read: 3966599
      cache_write: 21583
      cost: 1.0183
---
# T-3710 The epic's board card shows its stories as total: ready|in progress|done at the bottom right

## Work

`$lib/server/board.ts` passes `stories` through from `board.get`. `BoardCard.svelte` shows an epic's `stories` at the right end of its detail row, where a story's parent sits, as `N: r|p|d` (total, ready, in progress, done), with the counts in words as its title and accessible name. A component test covers it; the examples file gains an epic example; the `/board` row of `design/system/flaiover-dashboard.md` says what the card shows.

Waits for T-3709, whose `stories` field on the card this reads.

## Done when

- An epic card with stories shows `N: r|p|d` at its bottom right, and one without shows nothing there.
- The flaiover tests and lint for the changed files pass.

## Notes
