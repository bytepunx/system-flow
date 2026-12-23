---
id: T-4368
type: task
nature: feature
title: Describe the merge page in the dashboard's design and the users' guide
status: done
parent: S-1028
owner: alex
created: 2026-12-22T14:02:46Z
updated: 2026-12-23T01:44:49Z
transitions:
  - to: ready
    at: 2026-12-23T01:36:54Z
    by: agent-S-1028
  - to: in-progress
    at: 2026-12-23T01:36:54Z
    by: agent-S-1028
  - to: done
    at: 2026-12-23T01:44:49Z
    by: agent-S-1028
stream: S-1028
tags: [dashboard, docs]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4366, T-4367]
usage:
  source: log
  seconds: 475
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 452
      output: 40209
      cache_read: 6297507
      cache_write: 215328
      cost: 3.3603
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
# T-4368 Describe the merge page in the dashboard's design and the users' guide

## Work

S-1028, all criteria: the design and the users' guide say what the page does, in the same story, as `documentation.md` asks.

- In `design/system/flaiover-dashboard.md`, add a row for `/merge/:id` to the Views table. Add rows for the three `/api/merge/[id]` routes to the API table, which `design-routes.test.ts` checks against `src/routes`. Add a section of its own, The merge page (S-1028), after The Upgrade page (S-1020). It says what the page reads and writes, which host action gates it, how it follows the story's notices, and the card's and the review page's links.
- In § The Upgrade page (S-1020), add one sentence saying that its rail, file, and block views take the side names a caller gives, and that the merge page shares them. Rewrite no other line of that section.
- In `docs/users/flaiover.md`, add a Merge page section next to Template upgrade. It says what the operator sees, how they settle a block, that an open block waits for them, and where the card and the review page link it.
- Write each step in the present tense, with no line that names a story still to come.
- It waits for T-4366 and T-4367, whose behaviour it describes.

## Done when

- Both documents describe the page, its links, and its gate, and the design's `updated` is bumped.
- `design-routes.test.ts` passes.
- `flai check --strict` and the markdown lint pass on both files.

## Notes
