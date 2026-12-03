---
id: T-3700
type: task
nature: feature
title: The board card shows the rebase step and the board reloads as the job moves
status: done
parent: S-0867
owner: alex
created: 2026-12-03T20:51:22Z
updated: 2026-12-03T21:30:22Z
transitions:
  - to: ready
    at: 2026-12-03T20:52:10Z
    by: agent-S-0867
  - to: in-progress
    at: 2026-12-03T21:23:11Z
    by: agent-S-0867
  - to: done
    at: 2026-12-03T21:30:22Z
    by: agent-S-0867
stream: S-0867
tags: []
touches: [flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, flaiover/src/lib/server/board.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, design/components/flaiover/src/lib/components/BoardCard.examples.json, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/events-socket.ts, flaiover/src/lib/events.ts, flaiover/src/lib/server/repo.ts, flaiover/src/lib/server/project-events.test.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/events-socket.test.ts, flaiover/src/lib/events.test.ts, flaiover/src/lib/server/repo-channel.test.ts]
after: [T-3697, T-3699]
usage:
  source: log
  seconds: 431
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 113
      output: 37109
      cache_read: 7643486
      cache_write: 299174
      cost: 3.9774
  strategic:
    - kind: orchestrator
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 5
          cache_read: 17145
          cache_write: 513
          cost: 0.0058
---
# T-3700 The board card shows the rebase step and the board reloads as the job moves

## Work

`flaiover/src/lib/server/board.ts` carries the card's `rebase` from `board.get` (T-3699's shape), and `BoardCard.svelte` shows it as one line, `rebasing`, `rebasing: closing out <tier>`, `rebasing: resolving conflicts`, or `rebasing: fixing <step>`, with `data-testid="rebase"`, built from the design tokens' utilities. The board page reloads the board on the notification T-3697 makes flai serve send as a resolve job starts, moves, and ends. The card's examples file gains an example with a rebase step. It waits for T-3697 (the notification it listens for) and T-3699 (the field it reads): second layer.

## Done when

- A component test shows each step's text, and none without `rebase`; the board test shows the reload on the notification.
- `flai test` on the changed paths passes.

## Notes
