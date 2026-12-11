---
id: T-3983
type: task
nature: feature
title: Describe how an open dashboard tab picks up a new deployment in the design and the user guide
status: done
parent: S-0942
owner: alex
created: 2026-12-11T18:05:12Z
updated: 2026-12-11T18:21:55Z
transitions:
  - to: ready
    at: 2026-12-11T18:21:46Z
    by: agent-S-0942
  - to: in-progress
    at: 2026-12-11T18:21:46Z
    by: agent-S-0942
  - to: done
    at: 2026-12-11T18:21:55Z
    by: agent-S-0942
stream: S-0942
tags: [dashboard]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/tech/sveltekit.md]
after: [T-3980, T-3982]
usage:
  source: log
  seconds: 9
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 3
      output: 2110
      cache_read: 340381
      cache_write: 16071
      cost: 0.2389
---
# T-3983 Describe how an open dashboard tab picks up a new deployment in the design and the user guide

## Work

Write what T-3980 and T-3982 built, in the present tense and naming no story still to come:

- `design/system/flaiover-dashboard.md`, § Runtime: one bullet on the HTML shell's `Cache-Control: no-cache` beside adapter-node's immutable `/_app/immutable/*`, and on how a tab learns of a new build (Kit's `version.json`, the poll interval, the checks on reconnection, visibility, and focus) and when it reloads. Bump `updated`.
- `docs/users/flaiover.md`, at **Live updates.**: what a user sees when the dashboard is upgraded under an open tab, and that no hard refresh is needed.
- `design/tech/sveltekit.md`: that `vite.config.ts` sets Kit's `version.pollInterval` beside the adapter.

Waits for T-3980 and T-3982: it describes what they built, as they built it.

## Done when

- The three documents say what the code does, `flai check --strict` and the markdown lint pass on them, and `flai test` passes on the changed files (the `design-routes` tier runs for the dashboard's design document).

## Notes
