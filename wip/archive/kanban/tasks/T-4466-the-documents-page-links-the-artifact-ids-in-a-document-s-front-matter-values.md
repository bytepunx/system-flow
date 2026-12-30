---
id: T-4466
type: task
nature: improvement
title: The documents page links the artifact IDs in a document's front matter values
status: done
parent: S-1051
owner: alex
created: 2026-12-23T05:55:46Z
updated: 2026-12-30T08:58:35Z
transitions:
  - to: ready
    at: 2026-12-30T08:54:50Z
    by: agent-S-1051
  - to: in-progress
    at: 2026-12-30T08:54:50Z
    by: agent-S-1051
  - to: done
    at: 2026-12-30T08:58:35Z
    by: agent-S-1051
stream: S-1051
tags: [dashboard]
touches: ["flaiover/src/routes/docs/[...path]/+page.svelte", flaiover/src/routes/docs/docs.svelte.test.ts]
after: [T-4465]
usage:
  source: log
  seconds: 225
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 22
      output: 5760
      cache_read: 1849303
      cache_write: 59135
      cost: 0.9107
  strategic:
    - kind: orchestrator
      seconds: 23
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 3
          output: 19
          cache_read: 136449
          cache_write: 24052
          cost: 0.2026
---
# T-4466 The documents page links the artifact IDs in a document's front matter values

## Work

Criteria 3 and 4, the front matter half. It waits for T-4465, since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732); the story waits for S-1048's module and `IdLink`.

- Each front matter value is drawn with its IDs linked in place of `String(v)`. A list, which the page draws as `JSON.stringify(v)` today, is drawn entry by entry, joined by a comma and a space. A nested object, such as an issue's `usage`, stays JSON. An empty list still reads `[]`, an empty value still reads `null`, and an entry that is itself an object or a list stays JSON. Any other value with no ID reads as it does now. Settled on TH-1598 and TH-1733.

## Done when

- The docs page test finds a linked `supersedes` entry on an ADR, a linked entry of a digest entry's `sources`, a nested object still drawn as JSON, and a value with no ID unchanged.
- The test also finds an empty list still drawn as `[]`, an empty value still drawn as `null`, and a list with no ID drawn as its entries joined by a comma and a space, with no link.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. planner-S-1051 added what an empty list, an empty value, and a nested entry read, and their tests, as approved on TH-1733.
