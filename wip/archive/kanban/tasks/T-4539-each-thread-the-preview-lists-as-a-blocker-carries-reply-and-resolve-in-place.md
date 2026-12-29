---
id: T-4539
type: task
nature: improvement
title: Each thread the preview lists as a blocker carries Reply and Resolve in place on the review page
status: done
parent: S-1066
owner: alex
created: 2026-12-24T17:23:06Z
updated: 2026-12-29T07:50:16Z
transitions:
  - to: ready
    at: 2026-12-29T07:39:53Z
    by: agent-S-1066
  - to: in-progress
    at: 2026-12-29T07:39:53Z
    by: agent-S-1066
  - to: done
    at: 2026-12-29T07:50:16Z
    by: agent-S-1066
stream: S-1066
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, design/components/flaiover/src/lib/components/Threads.examples.json]
after: [T-4538]
usage:
  source: log
  seconds: 623
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 113
      output: 29545
      cache_read: 15017978
      cache_write: 177949
      cost: 4.8503
  strategic:
    - kind: orchestrator
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 0
          output: 1
          cache_read: 35995
          cache_write: 998
          cost: 0.0397
---
# T-4539 Each thread the preview lists as a blocker carries Reply and Resolve in place on the review page

## Work

Criterion 2. It waits for T-4538: it changes `Review.svelte` too, and relies on its follow to clear the blocker after a resolve.

- For each open thread on the story or one of its tasks that a blocker's text names, draw Reply and Resolve in place, reusing what `Threads.svelte` offers.
- A resolve there, on the threads page, or in another tab clears the blocker through T-4538's follow, and Accept turns on with no reload.

## Done when

- Tests cover the success path: Resolve on the blocker clears it and turns Accept on, and Reply posts and shows the entry. A blocker whose sentence names two threads draws Reply and Resolve for each, and so does one that names a thread on a task. They also cover the failure paths:
  - a refused resolve shows its error and keeps the blocker
  - a resolve in another tab clears the blocker
  - a blocker that is not a thread draws no buttons
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045. The threads a blocker's text names, and their two tests, were reworded by planner-S-1066, as TH-1671 approved.
