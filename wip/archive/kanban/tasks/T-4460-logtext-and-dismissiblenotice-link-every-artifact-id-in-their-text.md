---
id: T-4460
type: task
nature: improvement
title: LogText and DismissibleNotice link every artifact ID in their text
status: done
parent: S-1049
owner: alex
created: 2026-12-23T05:55:13Z
updated: 2026-12-30T08:10:37Z
transitions:
  - to: ready
    at: 2026-12-30T08:04:03Z
    by: agent-S-1049
  - to: in-progress
    at: 2026-12-30T08:04:04Z
    by: agent-S-1049
  - to: done
    at: 2026-12-30T08:10:37Z
    by: agent-S-1049
stream: S-1049
tags: [dashboard]
touches: [flaiover/src/lib/components/LogText.svelte, flaiover/src/lib/components/LogText.svelte.test.ts, design/components/flaiover/src/lib/components/LogText.examples.json, flaiover/src/lib/components/DismissibleNotice.svelte, flaiover/src/lib/components/DismissibleNotice.svelte.test.ts, design/components/flaiover/src/lib/components/DismissibleNotice.examples.json, flaiover/src/lib/components/Inbox.svelte.test.ts, flaiover/src/routes/board/cardmenu.svelte.test.ts]
after: [T-4695]
usage:
  source: log
  seconds: 393
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 109
      output: 2994
      cache_read: 2138537
      cache_write: 27089
      cost: 0.6894
  strategic:
    - kind: orchestrator
      seconds: 20
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 5
          output: 53
          cache_read: 198654
          cache_write: 30136
          cost: 0.2891
---
# T-4460 LogText and DismissibleNotice link every artifact ID in their text

## Work

Criteria 1, 2, and 4 for these two components. It waits for nothing in this story; the story waits for S-1048's `lib/idlinks.ts` and `IdLink.svelte`.

- Each plain run `splitLogPaths` leaves is split again with `splitIds`, and each ID is drawn with `IdLink`. One component does both, so the two share the order of the splits.
- In `DismissibleNotice`, the ID split runs on the runs `linkSegments` leaves when `links` is given, and after `localTimes`, which already runs before `linkSegments`, so times still render.
- An example with IDs in each examples file.

## Done when

- Component tests find links for an `S-`, a `TH-`, and an `ADR-` ID in each, a log path holding an ID stays one log link, and a notice with `links` keeps its file buttons.
- Component tests also find that an ID inside a repository path, such as `wip/threads/TH-1595-plan.md`, stays text in both components; that a `DismissibleNotice` without `links` links its IDs; that a notice with an ID and a time still shows the local time; and that text with no ID is drawn as it is.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. planner-S-1049 changed the order of the splits in Work and added the second item of Done when, as approved on TH-1730.
