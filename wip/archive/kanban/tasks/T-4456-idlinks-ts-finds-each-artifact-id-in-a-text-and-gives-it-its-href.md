---
id: T-4456
type: task
nature: improvement
title: idlinks.ts finds each artifact ID in a text and gives it its href
status: done
parent: S-1048
owner: alex
created: 2026-12-23T05:54:47Z
updated: 2026-12-30T06:24:14Z
transitions:
  - to: ready
    at: 2026-12-30T06:13:28Z
    by: agent-S-1048
  - to: in-progress
    at: 2026-12-30T06:13:29Z
    by: agent-S-1048
  - to: done
    at: 2026-12-30T06:24:14Z
    by: agent-S-1048
stream: S-1048
tags: [dashboard]
touches: [flaiover/src/lib/idlinks.ts, flaiover/src/lib/idlinks.test.ts]
usage:
  source: log
  seconds: 645
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 162
      output: 8270
      cache_read: 2231350
      cache_write: 55884
      cost: 0.9966
    - model: claude-sonnet-5-6
      input: 39
      output: 20805
      cache_read: 1556562
      cache_write: 194173
      cost: 0.8492
  strategic:
    - kind: orchestrator
      seconds: 23
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 2
          output: 26
          cache_read: 92928
          cache_write: 2268
          cost: 0.1205
---
# T-4456 idlinks.ts finds each artifact ID in a text and gives it its href

## Work

Criteria 1 and 6, the unit half. It waits for nothing: the other tasks build on this module.

- One pattern for the kinds `E-`, `S-`, `T-`, `TH-`, `MS-`, `ADR-`, `I-`, and `D-`, three or more digits, as a whole word.
- `idHref(id)`: the item page for an epic, story, or task through `resolve('/items/[id]')`, `/threads?thread=<id>` for a thread, `/messages#<id>` for a conversation, and `/go/<id>` for an ADR, an issue, or a digest entry.
- `splitIds(text)`: plain runs and ID runs, in order. It runs after the log path split, so an ID inside a log path or a repository path stays part of that path, as `reasonParts` does with `splitLogPaths`.

## Done when

- Unit tests cover each kind's href, an ID at the start and end of a text, an ID inside a log path, a three-digit fixture ID, and look-alikes such as `MS-DOS` and `S-` with no digits.
- A unit test covers an ID inside a repository path, such as `wip/threads/TH-1595-plan.md`, which stays text.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.

Added by planner-S-1048 on 2026-12-29: `splitLogPaths` cuts out only paths ending in `.log`, so `splitIds` itself must leave an ID inside a repository path, such as `wip/threads/TH-1595-plan.md`. `parseFileRefs` in `lib/filelinks.ts` finds the markdown files under the layout's folders. The second item of Done when was approved on TH-1729.
