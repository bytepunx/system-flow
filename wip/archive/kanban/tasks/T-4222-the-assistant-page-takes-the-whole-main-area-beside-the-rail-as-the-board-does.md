---
id: T-4222
type: task
nature: feature
title: The Assistant page takes the whole main area beside the rail, as the board does
status: done
parent: S-0996
owner: alex
created: 2026-12-17T20:52:12Z
updated: 2026-12-17T20:53:10Z
transitions:
  - to: ready
    at: 2026-12-17T20:52:41Z
    by: agent-S-0996
  - to: in-progress
    at: 2026-12-17T20:52:41Z
    by: agent-S-0996
  - to: done
    at: 2026-12-17T20:53:10Z
    by: agent-S-0996
stream: S-0996
tags: []
touches: [flaiover/src/routes/+layout.svelte, flaiover/src/routes/layout.svelte.test.ts, design/system/flaiover-dashboard.md]
usage:
  source: log
  seconds: 29
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 16
      output: 2654
      cache_read: 1687557
      cache_write: 45982
      cost: 0.7585
  strategic:
    - kind: orchestrator
      seconds: 8
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 11
          cache_read: 31045
          cache_write: 847
          cost: 0.0116
---
# T-4222 The Assistant page takes the whole main area beside the rail, as the board does

## Work

The layout caps every page but `/board` at `max-w-6xl`, so on a wide window the Assistant page's chat stops growing and the rest is margin. Drop the cap on `/assistant` too, in `flaiover/src/routes/+layout.svelte`, and test in `layout.svelte.test.ts` that `/board` and `/assistant` have no cap while another page, such as `/threads`, keeps it. Say so in `design/system/flaiover-dashboard.md` where the board's width and the Assistant page are described. Waits for nothing.

## Done when

- `/assistant` has no `max-w-6xl` on `main`, and other pages but the board keep it.
- The layout test checks both and passes with `flai test`.
- The design names the pages that take the whole width.

## Notes
