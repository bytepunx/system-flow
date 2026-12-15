---
id: T-4105
type: task
nature: remediation
title: Let the operator waive an unticked criterion from the dashboard's item and review pages
status: done
parent: S-0969
owner: alex
created: 2026-12-15T20:25:42Z
updated: 2026-12-15T21:20:08Z
transitions:
  - to: ready
    at: 2026-12-15T20:48:46Z
    by: agent-S-0969
  - to: in-progress
    at: 2026-12-15T20:48:46Z
    by: agent-S-0969
  - to: done
    at: 2026-12-15T21:20:08Z
    by: agent-S-0969
stream: S-0969
tags: [dashboard]
touches: ["flaiover/src/routes/api/items/[id]/criteria/+server.ts", "flaiover/src/routes/api/items/[id]/criteria/criteria.test.ts", "flaiover/src/routes/items/[id]/+page.svelte", flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/system/flaiover-dashboard.md]
after: [T-4102]
usage:
  source: log
  seconds: 1882
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2830
      output: 30136
      cache_read: 3922328
      cache_write: 210138
      cost: 3.0757
---
# T-4105 Let the operator waive an unticked criterion from the dashboard's item and review pages

## Work

- Let `POST /api/items/[id]/criteria` (`flaiover/src/routes/api/items/[id]/criteria/+server.ts`) take the verbs `waive`, with a reason, and `unwaive`, passed to the host action `item.criteria` T-4102 extends.
- On the item page (`flaiover/src/routes/items/[id]/+page.svelte`) and the review page (`flaiover/src/lib/components/Review.svelte`, `flaiover/src/lib/review.ts`), show a waived criterion as waived, with who waived it, when, and why, and give each unticked criterion of a story in progress or in review a control to waive it with a reason, and a waived one a control to remove the waiver. Say beside the control that a waiver lets the story into review unticked and that acceptance still needs the criterion ticked.
- Describe the control in `design/system/flaiover-dashboard.md`, in the section on the review page or the item page.

Waits for T-4102: the route calls the verbs T-4102 adds to `item.criteria`. It shares no path with T-4104 and runs beside it.

## Done when

- `flaiover/src/routes/api/items/[id]/criteria/criteria.test.ts`, `flaiover/src/lib/review.test.ts`, and `flaiover/src/lib/components/Review.svelte.test.ts` cover a waive, an unwaive, and a waived criterion's display.
- `flai test` passes on the changed paths, svelte-check included.

## Notes
