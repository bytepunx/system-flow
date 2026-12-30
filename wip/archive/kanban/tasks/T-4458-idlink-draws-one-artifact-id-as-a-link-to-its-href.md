---
id: T-4458
type: task
nature: improvement
title: IdLink draws one artifact ID as a link to its href
status: done
parent: S-1048
owner: alex
created: 2026-12-23T05:54:57Z
updated: 2026-12-30T06:33:19Z
transitions:
  - to: ready
    at: 2026-12-30T06:31:01Z
    by: agent-S-1048
  - to: in-progress
    at: 2026-12-30T06:31:01Z
    by: agent-S-1048
  - to: done
    at: 2026-12-30T06:33:19Z
    by: agent-S-1048
stream: S-1048
tags: [dashboard]
touches: [flaiover/src/lib/components/IdLink.svelte, flaiover/src/lib/components/IdLink.svelte.test.ts, design/components/flaiover/src/lib/components/IdLink.examples.json]
after: [T-4456, T-4457]
usage:
  source: log
  seconds: 138
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 103
      output: 5285
      cache_read: 1425996
      cache_write: 35714
      cost: 0.6369
  strategic:
    - kind: orchestrator
      seconds: 22
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 25
          cache_read: 92926
          cache_write: 2267
          cost: 0.1205
---
# T-4458 IdLink draws one artifact ID as a link to its href

## Work

Criterion 3. It waits for T-4456, whose `idHref` it draws, and for T-4457, since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732).

- Props: the ID, an optional label shown in its place, and an optional class.
- The link carries the project the page is under, as `lib/projectlinks.ts` does for the links it tags.
- An examples file with one example per kind.

## Done when

- Component tests cover an item ID, a thread ID, an ADR ID, a label, and the project parameter.
- A component test covers a value that is no known ID, which is drawn as plain text with no link.
- `flai test` on the changed paths passes, `components.examples` included.

## Notes

Drafted by planner-E-0044.

Added by planner-S-1048 on 2026-12-29: the second item of Done when was approved on TH-1729.
