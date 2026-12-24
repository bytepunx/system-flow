---
id: T-4539
type: task
nature: improvement
title: Each thread the preview lists as a blocker carries Reply and Resolve in place on the review page
status: backlog
parent: S-1066
owner: alex
created: 2026-12-24T17:23:06Z
updated: 2026-12-24T17:23:06Z
transitions: []
stream: S-1066
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts]
after: [T-4538]
---
# T-4539 Each thread the preview lists as a blocker carries Reply and Resolve in place on the review page

## Work

Criterion 2. It waits for T-4538: it changes `Review.svelte` too, and relies on its follow to clear the blocker after a resolve.

- Beside each `thread_open` blocker the accept preview lists, draw Reply and Resolve in place, reusing what `Threads.svelte` offers.
- A resolve there, on the threads page, or in another tab clears the blocker through T-4538's follow, and Accept turns on with no reload.

## Done when

- Tests cover the success path: Resolve on the blocker clears it and turns Accept on, and Reply posts and shows the entry. They also cover the failure paths:
  - a refused resolve shows its error and keeps the blocker
  - a resolve in another tab clears the blocker
  - a blocker that is not a thread draws no buttons
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
